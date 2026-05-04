# Points Are Bad

A score-prediction web app where users predict football match scores, earn points, and compete on a leaderboard.

## Architecture

| Component | Directory | Tech |
|---|---|---|
| **API** | `points-are-bad/` | Go, Gin, GORM, PostgreSQL, Redis |
| **Frontend** | `frontend/` | Next.js, TypeScript, React Query |
| **Deploy** | `pab-deploy/` | CloudFormation, Kubernetes, Docker Compose |

## Running Locally

### Prerequisites

- Docker and Docker Compose
- Go 1.26+ (for development)
- Node.js (for frontend development)
- [pre-commit](https://pre-commit.com/) (for git hooks)

### Docker Compose

Start all services (API on port 8000, Postgres, Redis, Adminer):

```bash
docker compose up --build
```

This will:
- Build the Go API from `points-are-bad/Dockerfile`
- Start PostgreSQL (port 5432) and run the schema init script
- Start Redis (port 6379)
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
| Admin user | `admin@points-are-bad.com` | `password` |

## Integration Testing

The repository includes a full-stack API integration script at `scripts/integration_test.py`.

### What it covers

- Logs in first and reuses both the access token and refresh cookie across requests
- Exercises auth, match, points, prediction, and platform endpoints
- Verifies multiple expected response codes per endpoint (for example: unauthorized, bad request, success)
- Skips signup/email verification endpoints (`/auth/verify`, `/auth/create`)
- Includes `auth/delete` coverage and verifies deleting the only admin user is forbidden

### Run the integration script

Start the stack first:

```bash
docker compose up --build
```

Then run:

```bash
python scripts/integration_test.py
```

The script exits with code `0` on success and non-zero on failure.

### Optional environment variables

- `API_BASE_URL` (default: `http://localhost:8000`)
- `ADMIN_EMAIL` (default: `admin@points-are-bad.com`)
- `ADMIN_PASSWORD` (default: `password`)
- `REFRESH_COOKIE_NAME` (default: `X-Refresh-Token`)
- `REQUEST_TIMEOUT_SECONDS` (default: `10`)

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
