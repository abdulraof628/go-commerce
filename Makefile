SERVICES := product-service order-service notification-service api-gateway user-service
BACKEND_DIR := backend
FRONTEND_DIR := frontend
COMPOSE_FILE := $(BACKEND_DIR)/deployments/docker/docker-compose.yml

.PHONY: all test lint build clean docker-build docker-up docker-down help frontend-dev frontend-build

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

## ---- Backend Development ----

test: ## Run all backend tests
	cd $(BACKEND_DIR) && go test -v -race ./...

test-coverage: ## Run backend tests with coverage report
	cd $(BACKEND_DIR) && go test -v -race -coverprofile=coverage.out ./...
	cd $(BACKEND_DIR) && go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: $(BACKEND_DIR)/coverage.html"

lint: ## Run backend linter
	cd $(BACKEND_DIR) && golangci-lint run ./...

fmt: ## Format backend code
	cd $(BACKEND_DIR) && go fmt ./...

vet: ## Run go vet
	cd $(BACKEND_DIR) && go vet ./...

## ---- Backend Build ----

build: $(SERVICES) ## Build all backend services

$(SERVICES):
	cd $(BACKEND_DIR) && go build -ldflags="-s -w" -o bin/$@ ./services/$@/cmd

clean: ## Remove build artifacts
	rm -rf $(BACKEND_DIR)/bin/ $(BACKEND_DIR)/coverage.out $(BACKEND_DIR)/coverage.html

## ---- Frontend ----

frontend-dev: ## Start frontend dev server
	cd $(FRONTEND_DIR) && npm run dev

frontend-build: ## Build frontend for production
	cd $(FRONTEND_DIR) && npm run build

frontend-install: ## Install frontend dependencies
	cd $(FRONTEND_DIR) && npm install

## ---- Docker ----

docker-build: ## Build all Docker images
	@for svc in $(SERVICES); do \
		echo "Building $$svc..."; \
		docker build -f $(BACKEND_DIR)/deployments/docker/Dockerfile.$$svc -t ecommerce/$$svc:latest $(BACKEND_DIR); \
	done

docker-up: ## Start all services with docker-compose
	docker compose -f $(COMPOSE_FILE) up --build -d

docker-down: ## Stop all services
	docker compose -f $(COMPOSE_FILE) down -v

docker-logs: ## Show logs from all services
	docker compose -f $(COMPOSE_FILE) logs -f

## ---- Kubernetes ----

k8s-apply: ## Apply Kubernetes manifests
	kubectl apply -f $(BACKEND_DIR)/deployments/k8s/namespace.yaml
	kubectl apply -f $(BACKEND_DIR)/deployments/k8s/configmap.yaml
	kubectl apply -f $(BACKEND_DIR)/deployments/k8s/product-service/
	kubectl apply -f $(BACKEND_DIR)/deployments/k8s/order-service/
	kubectl apply -f $(BACKEND_DIR)/deployments/k8s/notification-service/
	kubectl apply -f $(BACKEND_DIR)/deployments/k8s/api-gateway/

k8s-delete: ## Delete Kubernetes resources
	kubectl delete namespace ecommerce

## ---- Full Stack ----

dev: docker-up frontend-dev ## Start backend (Docker) + frontend (dev)

ci: fmt vet lint test build frontend-build ## Run full CI pipeline locally
