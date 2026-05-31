# Kanban — dev orchestrator. See AGENTS.md §0 for the dev model
# (Postgres in Docker; Go server + Next.js on the host).

# Load .env if present and export to all recipes.
ifneq (,$(wildcard ./.env))
include .env
export
endif

# Robust tool resolution: prefer PATH, fall back to standard install locations.
GO   ?= $(shell command -v go 2>/dev/null || echo /usr/local/go/bin/go)
SQLC ?= $(shell command -v sqlc 2>/dev/null || echo $(HOME)/go/bin/sqlc)
PNPM ?= pnpm

# Defaults (overridable via .env or env — enables parallel worktrees, see §0).
PORT     ?= 8088
WEB_PORT ?= 3001
PGPORT   ?= 5544

.DEFAULT_GOAL := help
.PHONY: help env install db-up db-down db-reset migrate sqlc \
        server web dev build test lint typecheck clean

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

env: ## Create .env from .env.example if missing
	@test -f .env || (cp .env.example .env && echo "Created .env from .env.example")

install: ## Install JS deps
	$(PNPM) install

db-up: env ## Start Postgres and wait until healthy
	docker compose up -d postgres
	@echo "Waiting for Postgres to be healthy…"
	@until [ "$$(docker inspect -f '{{.State.Health.Status}}' kanban-postgres 2>/dev/null)" = "healthy" ]; do \
		sleep 1; printf '.'; done; echo " ready"

db-down: ## Stop Postgres (keep data)
	docker compose down

db-reset: ## Stop Postgres and DELETE its data volume, then start fresh
	docker compose down -v
	@$(MAKE) db-up migrate

migrate: ## Apply pending migrations
	cd server && $(GO) run ./cmd/migrate

sqlc: ## Regenerate typed SQL (pkg/db/generated)
	cd server && $(SQLC) generate

server: ## Run the Go API server (foreground)
	cd server && $(GO) run ./cmd/server

web: ## Run the Next.js dev server (foreground)
	$(PNPM) --filter web dev

dev: env db-up migrate ## Bring up Postgres + migrate + server + web together
	@echo "▶ server :$(PORT)   ▶ web :$(WEB_PORT)   (Ctrl-C stops both)"
	@trap 'kill 0' EXIT INT TERM; \
		( $(MAKE) server ) & \
		( $(MAKE) web ) & \
		wait

build: ## Build server binaries + web
	cd server && $(GO) build -o bin/server ./cmd/server && $(GO) build -o bin/migrate ./cmd/migrate
	$(PNPM) build

test: ## Run Go + JS tests
	cd server && $(GO) test ./...
	$(PNPM) test

lint: ## Lint Go + JS
	cd server && $(GO) vet ./...
	$(PNPM) lint

typecheck: ## TS typecheck across the workspace
	$(PNPM) typecheck

clean: ## Remove build artifacts
	rm -rf server/bin
	$(PNPM) -r exec rm -rf .next dist .turbo 2>/dev/null || true
