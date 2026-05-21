# AGENTS.md - predict

## Project Overview

`predict` is a Python prediction service that simulates football match scores using team attack/defense strengths stored in PostgreSQL. It exposes a REST API consumed by the `points-are-bad` Go API.

## Tech Stack

- **Framework**: Litestar
- **Database**: asyncpg (direct, no ORM)
- **Serialization**: msgspec
- **Model**: numpy-based Poisson simulation
- **Package manager**: uv

## Key Files

- `src/predict/main.py` — App entrypoint, creates Litestar app and runs uvicorn
- `src/predict/settings.py` — Configuration loaded from environment variables via msgspec_ext
- `src/predict/api/routes.py` — Route handlers (`/healthz`, `/predict`, `/predict/status`, `/predict/refresh`)
- `src/predict/api/lifespan.py` — App lifespan: opens DB pool, starts background polling task
- `src/predict/model/predictor.py` — Core prediction logic (Poisson sampling + probability grid)
- `src/predict/model/xg_provider.py` — Team registry, computes expected goals from attack/defense stats
- `src/predict/services/prediction.py` — Service layer with async lock, manages predictor state
- `src/predict/integrations/postgres/teams_client.py` — Polls teams table, checksum-based change detection
- `src/predict/schema/` — Request/response types (msgspec Structs)
- `Dockerfile` — Production image using uv
- `tests/` — pytest suite mirroring src structure

## Commands

```bash
uv run pytest tests/               # Run tests
uv run pre-commit run --all-files  # Run linters (ty, ruff check, ruff format)
uv run predict                     # Run dev server on port 9000
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/healthz` | Health check, includes readiness flag |
| GET | `/predict/status` | Predictor status (team count, last refresh, errors) |
| POST | `/predict/refresh` | Force reload teams from DB |
| POST | `/predict` | Run prediction for a home/away pair |

## Architecture Notes

- The service polls PostgreSQL for team data on startup and periodically (checksum-based, only refreshes on change).
- Team names are stored as-is (not casefolded); casefold is only applied during checksum computation.
- The Go API (`points-are-bad`) proxies admin requests to this service at `PREDICT_API_URL`.
- The predictor uses an LRU cache that is cleared on provider updates.

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `SQL_USERNAME` | `test` | PostgreSQL username |
| `SQL_PASSWORD` | `password` | PostgreSQL password |
| `SQL_HOST` | `postgres` | PostgreSQL host |
| `SQL_PORT` | `5432` | PostgreSQL port |
| `SQL_DB_NAME` | `db` | PostgreSQL database name |
| `DB_POLL_INTERVAL_SECONDS` | `300` | How often to poll for team changes |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:8000` | Allowed CORS origins |

## Testing

Tests are in `tests/` mirroring `src/predict/` structure. Uses pytest with pytest-asyncio (auto mode). No database required — unit tests only.

## Pre-commit

Configured in `.pre-commit-config.yaml`:
- ty type checking (excludes `scripts/` directory)
- ruff check with auto-fix
- ruff format
