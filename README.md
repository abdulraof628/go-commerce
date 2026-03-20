# GoCommerce

A full-stack microservices e-commerce platform built with Go, Next.js, PostgreSQL, and Apache Kafka.

## Architecture

```
┌─────────────┐     ┌──────────────────────────────────────────────┐
│  Next.js     │────▶│  API Gateway (port 8080)                     │
│  Frontend    │     │  - Reverse proxy, CORS, rate limiting, JWT   │
│  (port 3000) │     └────┬──────────┬──────────┬──────────────────┘
└─────────────┘          │          │          │
                         ▼          ▼          ▼
                  ┌──────────┐ ┌─────────┐ ┌──────────┐
                  │ Product  │ │  Order  │ │   User   │
                  │ Service  │ │ Service │ │ Service  │
                  │ :8081    │ │ :8082   │ │ :8083    │
                  └────┬─────┘ └────┬────┘ └────┬─────┘
                       │            │            │
                       ▼            │            ▼
                  ┌──────────┐      │       ┌──────────┐
                  │ Products │      │       │  Users   │
                  │    DB    │      │       │    DB    │
                  └──────────┘      │       └──────────┘
                                    ▼
                  ┌──────────┐ ┌─────────┐
                  │ Orders   │ │  Kafka  │
                  │    DB    │ └────┬────┘
                  └──────────┘      │
                                    ▼
                            ┌───────────────┐
                            │ Notification  │
                            │   Service     │
                            └───────────────┘
```

## Tech Stack

| Layer       | Technology                                  |
|-------------|---------------------------------------------|
| Frontend    | Next.js 16, React 19, TypeScript, Tailwind  |
| Backend     | Go 1.23, Gorilla Mux                        |
| Database    | PostgreSQL 16                               |
| Messaging   | Apache Kafka                                |
| Auth        | JWT (HS256), salted password hashing        |
| Containers  | Docker, Docker Compose                      |
| Orchestration | Kubernetes                                |
| CI/CD       | GitHub Actions                              |
| Logging     | Zap (structured logging)                    |

## Services

| Service              | Port | Description                                      |
|----------------------|------|--------------------------------------------------|
| API Gateway          | 8080 | Reverse proxy with auth, rate limiting, CORS     |
| Product Service      | 8081 | Product CRUD operations                          |
| Order Service        | 8082 | Order management, publishes Kafka events         |
| User Service         | 8083 | Registration, login, JWT authentication          |
| Notification Service | —    | Kafka consumer, reacts to order events           |

## Getting Started

### Prerequisites

- Go 1.23+
- Node.js 22+
- Docker & Docker Compose
- (Optional) kubectl for Kubernetes deployment

### Run with Docker Compose

```bash
# Start all backend services + databases + Kafka
make docker-up

# Install frontend dependencies and start dev server
make frontend-install
make frontend-dev
```

Or start everything together:

```bash
make dev
```

The frontend will be available at `http://localhost:3000` and the API gateway at `http://localhost:8080`.

### Run Locally (without Docker)

You'll need PostgreSQL and Kafka running locally, then:

```bash
# Backend
cd backend
go run ./services/product-service/cmd
go run ./services/order-service/cmd
go run ./services/user-service/cmd
go run ./services/api-gateway/cmd
go run ./services/notification-service/cmd

# Frontend
cd frontend
npm install
npm run dev
```

## Development

```bash
make test             # Run all backend tests
make test-coverage    # Generate HTML coverage report
make lint             # Run golangci-lint
make fmt              # Format Go code
make vet              # Run go vet
make build            # Compile all services
make ci               # Full local CI pipeline (fmt + vet + lint + test + build)
```

## Deployment

### Docker

```bash
make docker-build     # Build all service images
make docker-up        # Start the stack
make docker-down      # Stop and remove volumes
make docker-logs      # Tail logs
```

### Kubernetes

```bash
make k8s-apply        # Apply all manifests (namespace, configmaps, deployments)
make k8s-delete       # Tear down the ecommerce namespace
```

## Project Structure

```
├── backend/
│   ├── services/
│   │   ├── api-gateway/         # Reverse proxy + middleware
│   │   ├── product-service/     # Product CRUD
│   │   ├── order-service/       # Orders + Kafka producer
│   │   ├── user-service/        # Auth + user management
│   │   └── notification-service/# Kafka consumer
│   ├── pkg/                     # Shared libraries (logger, auth, kafka, health)
│   └── deployments/
│       ├── docker/              # Dockerfiles + docker-compose.yml
│       └── k8s/                 # Kubernetes manifests
├── frontend/
│   └── src/
│       ├── app/                 # Next.js pages (login, register, dashboard, products, orders)
│       ├── components/          # Reusable UI components
│       ├── lib/                 # API client, auth context, theme
│       └── types/               # TypeScript interfaces
└── Makefile
```

## License

MIT
