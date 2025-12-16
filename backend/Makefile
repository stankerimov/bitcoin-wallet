.PHONY: help build test clean docker-up docker-down migrate

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	go build -o bin/bitcoin-wallet cmd/server/main.go

test: ## Run tests
	go test -v -race -coverprofile=coverage.out ./...

test-integration: ## Run integration tests
	go test -v -tags=integration ./tests/integration/...

coverage: test ## Generate coverage report
	go tool cover -html=coverage.out -o coverage.html

docker-up: ## Start all services
	docker compose up --build

docker-down: ## Stop all services
	docker compose down -v

clean: ## Clean build artifacts
	rm -rf bin/ coverage.out coverage.html
	docker compose down -v

fmt: ## Format code
	go fmt ./...

lint: ## Run linter
	@which golangci-lint > /dev/null || (echo "golangci-lint not found in PATH, using GOPATH/bin" && export PATH="$(shell go env GOPATH)/bin:$$PATH")
	@golangci-lint run 2>/dev/null || $(shell go env GOPATH)/bin/golangci-lint run

.DEFAULT_GOAL := help

