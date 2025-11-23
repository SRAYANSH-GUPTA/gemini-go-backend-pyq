.PHONY: help build run test clean podman-build podman-run podman-stop docker-build docker-run docker-stop

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the Go application
	go build -o gemini-api-backend .

run: ## Run the application locally
	go run main.go

test: ## Run tests
	go test -v ./...

clean: ## Clean build artifacts
	rm -f gemini-api-backend
	go clean

# Podman commands
podman-build: ## Build Docker image with Podman
	podman build -t gemini-api-backend:latest .

podman-compose-up: ## Start services with Podman Compose
	podman-compose -f podman-compose.yml up -d

podman-compose-down: ## Stop services with Podman Compose
	podman-compose -f podman-compose.yml down

podman-run: podman-build ## Build and run with Podman
	podman run -d \
		--name gemini-api-backend \
		-p 8080:8080 \
		--env-file .env \
		--security-opt no-new-privileges=true \
		--read-only \
		--tmpfs /tmp:rw,noexec,nosuid,size=100m \
		gemini-api-backend:latest

podman-stop: ## Stop and remove Podman container
	podman stop gemini-api-backend || true
	podman rm gemini-api-backend || true

podman-logs: ## View Podman container logs
	podman logs -f gemini-api-backend

# Docker commands
docker-build: ## Build Docker image
	docker build -t gemini-api-backend:latest .

docker-compose-up: ## Start services with Docker Compose
	docker-compose up -d

docker-compose-down: ## Stop services with Docker Compose
	docker-compose down

docker-run: docker-build ## Build and run with Docker
	docker run -d \
		--name gemini-api-backend \
		-p 8080:8080 \
		--env-file .env \
		--security-opt no-new-privileges=true \
		--read-only \
		--tmpfs /tmp:rw,noexec,nosuid,size=100m \
		gemini-api-backend:latest

docker-stop: ## Stop and remove Docker container
	docker stop gemini-api-backend || true
	docker rm gemini-api-backend || true

docker-logs: ## View Docker container logs
	docker logs -f gemini-api-backend

# Development
dev: ## Run in development mode with hot reload (requires air)
	air

install-deps: ## Install Go dependencies
	go mod download
	go mod tidy

install-air: ## Install air for hot reload
	go install github.com/cosmtrek/air@latest
