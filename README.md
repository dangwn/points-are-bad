# Points Are Bad

A score-prediction web app where users predict football match scores, earn points, and compete on a leaderboard.

## Architecture

| Component | Directory | Tech |
|---|---|---|
| **API** | `points-are-bad/` | Go, Gin, GORM, PostgreSQL, RabbitMQ, Redis |
| **Frontend** | `frontend/` | Next.js, TypeScript, React Query |
| **Deploy** | `pab-deploy/` | CloudFormation, Kubernetes, Docker Compose |

## Running Locally

### Prerequisites

- Docker and Docker Compose
- Go 1.26+ (for development)
- Node.js (for frontend development)
- [pre-commit](https://pre-commit.com/) (for git hooks)

### Docker Compose

Start all services (API on port 8000, Postgres, Redis, RabbitMQ, Adminer):

```bash
docker compose up --build
```

This will:
- Build the Go API from `points-are-bad/Dockerfile`
- Start PostgreSQL (port 5432) and run the schema init script
- Start Redis (port 6379) and RabbitMQ (ports 5672, 15672)
- Start Adminer (port 8888) for database inspection
- Wait for all dependencies to be healthy before starting the API

The API will be available at `http://localhost:8000`. Swagger docs at `http://localhost:8000/swagger/index.html`.

To stop:

```bash
docker compose down
```

To stop and remove persisted data:

```bash
docker compose down -v
```

### Default Credentials

| Service | Username | Password |
|---|---|---|
| PostgreSQL | `test` | `password` |
| RabbitMQ | `guest` | `guest` |
| Admin user | `admin@points-are-bad.com` | `password` |

RabbitMQ management UI is at `http://localhost:15672`.

## Pre-commit Hooks

### Setup

```bash
pip install pre-commit
pre-commit install
```

### Required Tools

The Go hooks need these tools installed locally:

```bash
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### Hooks

Hooks run automatically on `git commit` for staged Go files:

| Hook | Description |
|---|---|
| `go-fmt` | Formats Go source with `gofmt` |
| `go-imports` | Organizes imports with `goimports` |
| `go-mod-tidy` | Cleans up `go.mod` / `go.sum` |
| `go-vet` | Static analysis |
| `go-build` | Verifies compilation |
| `golangci-lint` | Lints with `.golangci.yml` config |

Run all hooks manually:

```bash
pre-commit run --all-files
```

Run a specific hook:

```bash
pre-commit run go-vet --all-files
```
