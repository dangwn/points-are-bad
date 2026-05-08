# AGENTS.md

## Repo shape (do not assume a single app)
- `frontend/`: Next.js 13 Pages Router UI (`npm` scripts only).
- `points-are-bad/`: Go API service (Gin + Postgres + Redis + in-process email queue worker).
- `pab-local/`: local self-hosted deployment environment (Nix + Docker Compose + Cloudflare Tunnel).

## Highest-value command truths
- Frontend (`frontend/`): `npm run dev`, `npm run build`, `npm run start`, `npm run lint`.
- Go API (`points-are-bad/`): run/build from this directory (`go run .`, `go build .`).
- Root local data services: `docker compose up` uses `docker-compose.yml` to start Postgres/Redis/Adminer and seeds schema from `pab-local/tables_create.sql`.
- No CI workflows are present in this repo (`.github/workflows` missing).

## Critical gotchas agents miss
- Backend DB env var is `SQL_DB_NAME` (not `SQL_DB`); see `points-are-bad/config/config.go`.
- Backend build needs CGO + `librdkafka` available (Kafka package is in module deps); Dockerfile installs it explicitly.
- Frontend defaults to production hosts unless overridden: `NEXT_PUBLIC_API_HOST=https://api.pointsarebad.com`, `NEXT_PUBLIC_CLIENT_HOST=https://pointsarebad.com` (`frontend/src/lib/constants.ts`).
- API routes are mounted at root paths (for example `/auth/*`, `/match/*`, `/points/*`, `/prediction/*`, `/admin/*`), plus platform defaults `/healthz`, `/config`, `/info`.
- Auth/session model: access token in `localStorage` key `access_token`; refresh token cookie name `X-Refresh-Token`.

## Existing instruction files worth reading first
- `frontend/AGENTS.md`
- `pab-local/AGENTS.md`
- `points-are-bad/AGENTS.md`
