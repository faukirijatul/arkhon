package handler

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/faukirijatul/arkhon/backend/internal/response"
	"github.com/gin-gonic/gin"
)

type RequestItem struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateRequestInput struct {
	Title       string `json:"title" binding:"required,min=3,max=120"`
	Description string `json:"description" binding:"max=1000"`
	Severity    string `json:"severity" binding:"required,oneof=low medium high critical"`
}

type RequestHandler struct {
	mu     sync.RWMutex
	items  []RequestItem
	nextID int
}

func NewRequestHandler() *RequestHandler {
	return &RequestHandler{
		nextID: 1,
	}
}

func (h *RequestHandler) Create(c *gin.Context) {
	var input CreateRequestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	item := RequestItem{
		ID:          h.nextID,
		Title:       input.Title,
		Description: input.Description,
		Severity:    input.Severity,
		Status:      "draft",
		CreatedAt:   time.Now().UTC(),
	}
	h.items = append(h.items, item)
	h.nextID++
	response.JSON(c, http.StatusCreated, item)
}

func (h *RequestHandler) List(c *gin.Context) {
	status := c.DefaultQuery("status", "")
	severity := c.DefaultQuery("severity", "")

	h.mu.RLock()
	defer h.mu.RUnlock()

	filtered := make([]RequestItem, 0)
	for _, item := range h.items {
		if (status == "" || item.Status == status) && (severity == "" || item.Severity == severity) {
			filtered = append(filtered, item)
		}
	}

	response.JSON(c, http.StatusOK, filtered)
}

func (h *RequestHandler) GetByID(c *gin.Context) {
	idParam, err := strconv.Atoi(c.Param("id"))
	if err != nil || idParam <= 0 {
		response.Error(c, http.StatusBadRequest, "INVALID_ID", "Invalid request ID")
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, item := range h.items {
		if item.ID == idParam {
			response.JSON(c, http.StatusOK, item)
			return
		}
	}
	response.Error(c, http.StatusNotFound, "NOT_FOUND", "Request not found")
}
