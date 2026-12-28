package main

import (
	"net/http"

	"github.com/faukirijatul/arkhon/backend/internal/handler"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	reqHandler := handler.NewRequestHandler()

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "arkhon-api"})
	})

	v1 := r.Group("/api/v1")
	v1.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	v1.POST("/requests", reqHandler.Create)
	v1.GET("/requests", reqHandler.List)
	v1.GET("/requests/:id", reqHandler.GetByID)

	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
