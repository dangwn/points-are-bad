# CLAUDE.md - Points Are Bad (Go API)

## Project Overview

Monolithic Go API server for "Points Are Bad", a score-prediction web app where users predict football match scores, earn points, and compete on a leaderboard. Handles authentication, match management, predictions, scoring, and email verification.

## Tech Stack

- **Language**: Go 1.26
- **Web Framework**: Gin
- **Database**: PostgreSQL via GORM
- **Message Queue**: RabbitMQ (amqp091-go)
- **Cache**: Redis (go-redis/v9)
- **Auth**: JWT (golang-jwt) with access + refresh tokens
- **Email**: AWS SES
- **Docs**: Swagger via swag/gin-swagger

## Directory Structure

```
points-are-bad/
  main.go               # Entry point - wires config, services, routes, swagger
  Dockerfile            # Multi-stage Alpine build (CGO enabled for librdkafka)
  config/               # Centralized env-var config (all packages read from here)
  auth/                 # JWT token creation and decoding
  email/                # Email verification handler (RabbitMQ consumer, SES sender, Redis token store)
  gateway/              # HTTP handlers, CORS middleware, route registration
  docs/                 # Generated swagger docs
  internal/
    db/                 # GORM database operations (users, matches, predictions, points)
      schema/           # GORM models and API request/response types
    platform/           # API framework (engine, routing, config, middleware, compilation)
      errors/           # Typed error types
      services/
        rabbitmq/       # Publisher/consumer abstractions with local mocks
        redis/          # Client abstraction with local mock
        requests/       # HTTP client wrapper
    shared/
      datastructures/   # Bounded deque
      functools/        # Generic GetEnv helper
      logging/          # Leveled logger
```

## Build and Run

```bash
go build ./...          # Build all packages
go vet ./...            # Static analysis
go test ./...           # Run tests (none exist yet)
golangci-lint run       # Lint (config in repo root .golangci.yml)
```

## API Endpoints

All routes are registered in `gateway/router.go`:

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | /auth/login | No | Login, returns access + refresh tokens |
| DELETE | /auth/logout | No | Clears refresh token cookie |
| POST | /auth/refresh | Cookie | Refreshes tokens via refresh cookie |
| POST | /auth/verify | No | Sends verification email |
| POST | /auth/create | Token | Creates user from verification token |
| DELETE | /auth/delete | JWT | Deletes current user |
| GET | /auth/display | JWT | Returns current user info |
| PUT | /auth/update/username | JWT | Updates username |
| PUT | /auth/update/password | JWT | Updates password |
| GET | /match | No | List matches (date range, cached) |
| POST | /match | Admin | Create match |
| PUT | /match | Admin | Update match |
| DELETE | /match | Admin | Delete match |
| GET | /match/full | Admin | List matches with goals |
| GET | /points | JWT | Get current user's points |
| GET | /points/leaderboard | No | Paginated leaderboard |
| POST | /points/calculate | Admin | Recalculate all points |
| GET | /prediction | JWT | Get current user's predictions |
| PUT | /prediction | JWT | Update predictions |
| GET | /healthz | No | Health check |
| GET | /swagger/*any | No | Swagger UI |

## Key Conventions

- **Handler signature**: All route handlers take `(*platform.PABApi, *gin.Context)` - the PABApi provides access to all services (DB, Redis, RabbitMQ, Logger).
- **Config**: All environment variables are read once in `config/config.go` using the generic `functools.GetEnv` helper. Other packages import from `config`.
- **Naming**: Go MixedCaps convention. Initialisms are uppercase (`SQL`, `HTTP`, `API`, `URL`, `JWT`).
- **Doc comments**: Public functions and types have concise doc comments. No inline comments unless the "why" is non-obvious.
- **Error handling**: Typed errors in `internal/platform/errors/`. Errcheck exclusions for fire-and-forget operations are in `.golangci.yml`.
- **Local mocks**: Redis, RabbitMQ publisher, and consumer all have local mock implementations for development without external services.
- **First user is admin**: `CreateUser` automatically makes the first registered user an admin.
