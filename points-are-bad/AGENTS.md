# AGENTS.md - Points Are Bad (Go API)

## Project Overview

Monolithic Go API server for "Points Are Bad", a score-prediction web app where users predict football match scores, earn points, and compete on a leaderboard. Handles authentication, match management, predictions, scoring, and WhatsApp verification.

## Tech Stack

- **Language**: Go 1.26
- **Web Framework**: Gin
- **Database**: PostgreSQL via GORM
- **Async processing**: In-process buffered channel for WhatsApp verification delivery
- **Cache**: Redis (go-redis/v9)
- **Auth**: JWT (golang-jwt) with access + refresh tokens
- **WhatsApp**: WhatsMeow (session + verification delivery)
- **Docs**: Swagger via swag/gin-swagger

## Directory Structure

```
points-are-bad/
  main.go               # Entry point - wires config, services, routes, swagger
  Dockerfile            # Multi-stage Alpine build (CGO enabled for librdkafka)
  config/               # Centralized env-var config split by concern (app/auth/sql/redis/aws)
  auth/                 # JWT token creation and decoding
  whatsapp/             # WhatsApp verification handler (buffered queue worker, session/pairing, Redis token store)
  gateway/              # HTTP handlers, CORS middleware, route registration
  docs/                 # Generated swagger docs
  internal/
    db/                 # GORM database operations (users, matches, predictions, points)
      schema/           # GORM models and API request/response types
    platform/           # API framework (engine, routing, config, middleware, compilation)
      errors/           # Typed error types
      services/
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
go test ./...           # Run unit tests (includes internal/db utility tests)
golangci-lint run       # Lint (config in repo root .golangci.yml)
```

## API Endpoints

All routes are registered in `gateway/router.go`:

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | /auth/login | No | Login, returns access + refresh tokens |
| DELETE | /auth/logout | No | Clears refresh token cookie |
| POST | /auth/refresh | Cookie | Refreshes tokens via refresh cookie |
| POST | /auth/verify | No | Sends verification WhatsApp |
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
| GET | /admin/users | Admin | List users (username, email, points) with regex search + pagination |
| PUT | /admin/users/password | Admin | Update a user's password by email |
| GET | /healthz | No | Health check |
| GET | /swagger/*any | No | Swagger UI |

## Key Conventions

- **Handler signature**: All route handlers take `(*platform.PABApi, *gin.Context)` - the PABApi provides access to all services (DB, Redis, email verifier, Logger).
- **Config**: Environment variables are read once in the `config/` package using `functools.GetEnv`, split across files by concern (`app.go`, `auth.go`, `sql.go`, `redis.go`, `aws.go`). Other packages import from `config`.
- **Naming**: Go MixedCaps convention. Initialisms are uppercase (`SQL`, `HTTP`, `API`, `URL`, `JWT`).
- **Doc comments**: Public functions and types have concise doc comments. No inline comments unless the "why" is non-obvious.
- **Context propagation**: DB methods accept `context.Context`; handlers pass `c.Request.Context()` so request cancellation/timeouts flow to DB queries.
- **DB startup behavior**: SQL driver initialization is fail-fast. `NewDriver` opens GORM, obtains `*sql.DB`, pings Postgres with a timeout, and panics on failure.
- **Error handling**: Typed errors in `internal/platform/errors/`. Errcheck exclusions for fire-and-forget operations are in `.golangci.yml`.
- **Async verification**: `/auth/verify` enqueues work to an internal buffered channel processed by a goroutine; token storage remains in Redis.
- **First user is admin**: `CreateUser` automatically makes the first registered user an admin.
