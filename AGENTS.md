# AGENTS.md

## Repo shape (do not assume a single app)
- `frontend/`: Next.js 13 Pages Router UI (`npm` scripts only).
- `points-are-bad/`: Go API service (Gin + Postgres + Redis + in-process email queue worker).
- `pab-deploy/`: infra/deploy assets (K8s + CloudFormation + one-off Python jobs), partly separate from the Go app in this repo.

## Highest-value command truths
- Frontend (`frontend/`): `npm run dev`, `npm run build`, `npm run start`, `npm run lint`.
- Go API (`points-are-bad/`): run/build from this directory (`go run .`, `go build .`).
- Root local data services: `docker compose up` uses `docker-compose.yml` to start Postgres/Redis/Adminer and seeds schema from `pab-deploy/tables_create.sql`.
- K8s deploy order is encoded in `pab-deploy/k8s/deploy.sh`; follow that script instead of ad-hoc `kubectl apply`.
- No CI workflows are present in this repo (`.github/workflows` missing).

## Critical gotchas agents miss
- Backend DB env var is `SQL_DB_NAME` (not `SQL_DB`); see `points-are-bad/config/config.go`.
- Backend build needs CGO + `librdkafka` available (Kafka package is in module deps); Dockerfile installs it explicitly.
- Frontend defaults to production hosts unless overridden: `NEXT_PUBLIC_API_HOST=https://api.points-are-bad.com`, `NEXT_PUBLIC_CLIENT_HOST=https://points-are-bad.com` (`frontend/src/lib/constants.ts`).
- API routes are mounted at root paths (for example `/auth/*`, `/match/*`, `/points/*`, `/prediction/*`, `/admin/*`), plus platform defaults `/healthz`, `/config`, `/info`.
- Auth/session model: access token in `localStorage` key `access_token`; refresh token cookie name `X-Refresh-Token`.

## Deploy/infra caveats
- `pab-deploy/local/deploy.sh` starts only infra containers from `pab-deploy/local/docker-compose-arm.yml` and then executes `tables_create.sql` via `psql`.
- `pab-deploy/jobs/db-migrations/src/run_migrations.py` always does `stamp head` + `revision --autogenerate` + `upgrade head`; running it can create a new migration revision every time.
- `pab-deploy/k8s/teardown.sh` contains a hardcoded absolute path (`/Users/dan/...`) and a destructive `rm -rf`; do not run unedited.

## Existing instruction files worth reading first
- `frontend/AGENTS.md`
- `pab-deploy/AGENTS.md`
