# Makefile for International Artist Merch Platform

.PHONY: help setup dev test test-unit test-integration test-e2e lint fmt vet tidy coverage clean install-hooks

# Go commands
GO_CMD=go
GO_FILES=$(shell find . -name "*.go" -not -path "./vendor/*" -not -path "./.git/*")

# Node commands
NODE_CMD=npm
TS_FILES=$(shell find frontend -name "*.ts" -o -name "*.tsx" 2>/dev/null || echo "")

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ============================================================================
# Setup
# ============================================================================

setup: ## Install dependencies and setup hooks
	@echo "Setting up development environment..."
	git config core.hooksPath .githooks
	@chmod +x .githooks/pre-commit .githooks/pre-push
	$(MAKE) tidy
	@echo "Done! Hooks installed and dependencies updated."

install-hooks: ## Install git hooks
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-commit .githooks/pre-push

# ============================================================================
# Development
# ============================================================================

dev: ## Run development server
	$(GO_CMD) run cmd/server/main.go

dev-frontend: ## Run frontend development server
	cd frontend && $(NODE_CMD) run dev

# ============================================================================
# Testing
# ============================================================================

test: ## Run all tests (unit + integration)
	$(MAKE) test-unit
	$(MAKE) test-integration

test-unit: ## Run unit tests
	$(GO_CMD) test -short -race ./...

test-integration: ## Run integration tests
	$(GO_CMD) test -race -tags=integration ./...

test-e2e: ## Run end-to-end tests (requires running server)
	$(NODE_CMD) run test:e2e

coverage: ## Generate coverage report
	$(GO_CMD) test -race -coverprofile=coverage.out ./...
	$(GO_CMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# ============================================================================
# Code Quality
# ============================================================================

lint: ## Run linters
	@echo "Running golangci-lint..."
	golangci-lint run ./... || echo "Install golangci-lint: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
	@echo "Running eslint..."
	cd frontend && npx eslint src/ --max-warnings 0 || true

fmt: ## Format code
	$(GO_CMD) fmt ./...
	cd frontend && $(NODE_CMD) run format || true

vet: ## Run go vet
	$(GO_CMD) vet ./...

tidy: ## Tidy go modules
	$(GO_CMD) mod tidy

# ============================================================================
# Database
# ============================================================================

migrate: ## Run database migrations
	$(GO_CMD) run cmd/migrate/main.go

migrate-create: ## Create new migration (usage: make migrate-create name=add_users_table)
	$(GO_CMD) run -tags migrate cmd/migrate/main.go create $(name)

db-reset: ## Reset database (WARNING: destroys all data)
	@echo "Dropping all tables..."
	$(GO_CMD) run cmd/migrate/main.go reset
	$(MAKE) migrate

# ============================================================================
# Build
# ============================================================================

build: ## Build Go binary
	$(GO_CMD) build -o bin/server ./cmd/server

build-frontend: ## Build frontend
	cd frontend && $(NODE_CMD) run build

# ============================================================================
# Clean
# ============================================================================

clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out coverage.html
	cd frontend && rm -rf dist