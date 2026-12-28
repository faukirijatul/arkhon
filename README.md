# Arkhon

**Arkhon** *(from Greek: ἄρχων — ruler / steward)* is an enterprise multi-tenant incident, change-request, and approval workflow platform built with Go (Gin), React (TypeScript), PostgreSQL, Redis, Docker, Terraform, and AWS.

> **Status:** In active development.

## Planned Core Features

- **Multi-Tenant Workspaces:** Strict organization-level data isolation (`org_id`).
- **Role-Based Access Control (RBAC):** Tiered permissions (`owner`, `admin`, `approver`, `member`).
- **Stateful Approval Workflow:** Controlled lifecycle transitions (`draft` → `pending_approval` → `approved` / `rejected` → `in_progress`) protected by atomic database transactions.
- **Immutable Audit Logs:** Append-only history tracking every sensitive action and state change.
- **Performance & Reliability:** Redis cache-aside, API rate limiting, graceful shutdown, Prometheus metrics, and background worker pool for async SLA/notification jobs.
- **Infrastructure & CI/CD:** Fully containerised with Docker, provisioned on AWS using Terraform, and deployed automatically via GitHub Actions.

## Tech Stack

- **Backend:** Go 1.27, Gin, PostgreSQL (`pgx`), Redis (`go-redis`), JWT, `slog`, Prometheus
- **Frontend:** React, TypeScript, Vite, Tailwind CSS, TanStack Query
- **DevOps & Cloud:** Docker, Caddy / Nginx, GitHub Actions, GHCR, Terraform, AWS (EC2, VPC, IAM, S3)

## Repository Structure

```text
arkhon/
├── backend/           # Go + Gin REST API
├── frontend/          # React + TypeScript web application
├── infra/
│   └── terraform/     # AWS Infrastructure as Code
├── deploy/            # Production Compose, reverse proxy, monitoring, backup scripts
├── .github/
│   └── workflows/     # CI/CD pipelines (GitHub Actions)
├── .env.example
├── .gitignore
└── README.md
```
