# Points Are Bad

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white) ![Next.js](https://img.shields.io/badge/Next.js-13-000000?logo=nextdotjs&logoColor=white) ![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white) ![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)

Predict scores. Climb the table. Defend your bragging rights.

Points Are Bad is a football score-prediction app where users forecast match results, earn points, and compete on the leaderboard.

---

## Repo Layout

- `frontend/` - Next.js client app
- `points-are-bad/` - Go API (Gin + Postgres + Redis)
- `pab-local/` - local self-hosted deployment environment (Nix + Docker Compose + Cloudflare Tunnel)

---

## Quick Start (Local)

Prereqs: Docker, Node.js, Go.

1) Start the local stack (API + Postgres + Redis + Adminer):

```bash
docker compose up --build
```

2) Open:

- API: `http://localhost:8000`
- Swagger: `http://localhost:8000/swagger/index.html`
- Adminer: `http://localhost:8888`

3) Stop:

```bash
docker compose down
```

Remove data too:

```bash
docker compose down -v
```

Default admin login: `admin@pointsarebad.com` / `password`

---

## Integration Test

Run after the stack is up:

```bash
uv run --with requests python scripts/integration_test.py
```

The script validates auth, matches, points, predictions, and admin endpoints.

---

## Common Dev Commands

Frontend (`frontend/`):

```bash
npm run dev
npm run lint
```

API (`points-are-bad/`):

```bash
go build ./...
go vet ./...
```

---

## Pre-commit

Install hooks:

```bash
pre-commit install
```

Run all hooks manually:

```bash
pre-commit run --all-files
```

Hooks include Go formatting/lint/build checks and Swagger docs generation.
