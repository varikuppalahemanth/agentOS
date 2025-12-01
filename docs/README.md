# AgentOS Marketplace Monorepo

This repository contains the source code for the production-grade SaaS AgentOS Marketplace. It is built as a monorepo containing a Go microservices backend, a Next.js web frontend, and a Docker-based deployment stack.

## Architecture Overview

The system is composed of the following main components:

1.  **Go Microservices:** A set of high-performance microservices built with Go (Gin/Chi for HTTP, gRPC for inter-service communication).
2.  **API Gateway:** A central entry point for all external HTTP traffic, handling routing, authentication, and rate limiting.
3.  **Next.js Web UI:** A modern, responsive web application built with Next.js, TypeScript, Tailwind CSS, and shadcn/ui.
4.  **Deployment:** Orchestrated using `docker-compose` for a local development environment.

## Services

| Service | Technology | Core Functionality |
| :--- | :--- | :--- |
| `gateway` | Go (Gin) | API Gateway, routing, authentication middleware |
| `auth` | Go (gRPC) | User authentication, JWT management, RBAC |
| `users` | Go (gRPC) | User and organization management |
| `agents` | Go (gRPC) | Agent publishing, metadata, and licensing logic |
| `marketplace` | Go (gRPC) | Agent listings, browsing, and purchase flow |
| `billing` | Go (gRPC) | Invoice generation, payment processing integration |
| `usage` | Go (gRPC) | Usage metering and reporting |
| `search` | Go (gRPC) | Indexing and search functionality (Meilisearch integration) |
| `notifications` | Go (gRPC) | Email, push, and in-app notifications (Redis for queues) |
| `web` | Next.js | User interface for browsing, buying, and managing agents |

## Getting Started

### Prerequisites

*   Docker and Docker Compose
*   Go (1.21+)
*   Node.js and pnpm (for web development)

### 1. Setup Environment

Copy the example environment file and fill in the secrets:

\`\`\`bash
cp .env.example .env
# Edit .env to set your desired passwords and keys
\`\`\`

### 2. Build and Run

Use the provided `Makefile` to manage the stack:

\`\`\`bash
# Build all services and the web UI
make build

# Start the entire stack in detached mode
make up

# Stop and remove all containers and volumes
make down
\`\`\`

The web application will be available at `http://localhost:3000` and the API Gateway at `http://localhost:8080`.

## Observability (Placeholder)

The Go services are structured to include OpenTelemetry for distributed tracing and metrics, and centralized logging via a structured logger (e.g., Zap or Logrus).

**TODO:** Implement a dedicated `observability` service and integrate a tool like Prometheus/Grafana/Jaeger into the `docker-compose.yml`.

## Next Steps

1.  Implement gRPC service definitions (`.proto` files) and generate stubs.
2.  Wire up gRPC clients in the `gateway` service.
3.  Implement database models and migration logic in each service.
4.  Flesh out the Next.js UI with proper routing and API calls.
