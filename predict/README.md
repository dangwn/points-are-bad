# Predict Service

Litestar API backend for football score prediction.

## Architecture

- Prediction UI lives in the Next.js admin area (`frontend/src/modules/admin/PredictAdmin.tsx`).
- This service exposes prediction and runtime endpoints on port `9000`.
- `XGProvider` and `Predictor` (sync, CPU-bound) are the scoring engine.
- `PredictionService` owns the predictor behind an `asyncio.Lock` to prevent race conditions during provider swaps.
- `integrations/postgres.py` polls the DB on a fixed cadence and updates the predictor only when the teams checksum changes.
- `integrations/rabbitmq.py` provides a produce-only async RabbitMQ client for outgoing messages.

## Runtime Data Source

- Team strength data is loaded from PostgreSQL (`teams` table) via `PostgresTeamPoller`.
- Change detection uses SHA-256 checksumming of serialised team rows.
- `predict/data/teams.csv` remains for local reference only.

## Authentication

- Predict endpoints delegate admin validation to Go `GET /auth/display`.
- The incoming `Authorization` header is forwarded unchanged.
- Missing or non-admin tokens are rejected as unauthorized.

## Refresh Behavior

- A startup refresh runs when the service boots.
- Manual refresh is available via `POST /predict/refresh`.
- Background polling runs every `PREDICT_POLL_INTERVAL_SECONDS` and refreshes only when the teams table checksum changes.

## Endpoints

- `GET /healthz` (no auth): service health and readiness.
- `GET /predict/status` (admin auth): runtime status and team snapshot metadata.
- `POST /predict/refresh` (admin auth): force rebuild from current teams.
- `POST /predict` (admin auth): run score prediction.

## Configuration

- `SQL_USERNAME`, `SQL_PASSWORD`, `SQL_HOST`, `SQL_PORT`, `SQL_DB_NAME`
- `GO_API_BASE_URL` (default: `http://localhost:8000`)
- `RABBITMQ_URL` (default: `amqp://guest:guest@localhost:5672/`)
- `PREDICT_POLL_INTERVAL_SECONDS` (default: `300`)
- `PREDICT_ALLOWED_ORIGINS` (comma-separated, default: `http://localhost:3000`)
