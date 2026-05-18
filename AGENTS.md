# AGENTS.md

## Top-Level Overview

This repository contains multiple services and environments for Points Are Bad:
- `frontend/`: Next.js frontend application.
- `points-are-bad/`: Go API service.
- `predict/`: Python prediction service (Litestar + asyncpg + numpy).
- `pab-local/`: Local self-hosted deployment environment (Nix + Docker Compose + Cloudflare Tunnel).

There is also an external service dependency when running the docker compose stack:
- `../sheep`: Separate Sheep repository used by local Docker Compose flows for WhatsApp-related message handling.

## Important Workspace Note

Root `docker-compose.yml` expects the Sheep repo to be cloned at:
- `../sheep`

If `../sheep` is missing, Sheep-related compose build/start steps will fail.

Integration tests are available via:
- `scripts/integration_test.py`

This script targets the local dev stack (API on `localhost:8000`) and should be run from the repository root after starting the required services.

## Dependency Installation Policy

Never install a version of a package that was published less than 30 days ago, unless explicitly instructed to by the user. Before installing any new dependency, check its publish date and select the latest version that is at least 30 days old.

How to check publish dates by ecosystem:
- **npm**: `npm view <package> time --json`
- **Go**: `go list -m -versions -json <module>` (check the `Time` field), or inspect the module proxy at `https://proxy.golang.org/<module>/@v/list` and `https://proxy.golang.org/<module>/@v/<version>.info`
- **Python (PyPI)**: `curl -s https://pypi.org/pypi/<package>/json | jq '.releases | to_entries[] | {version: .key, upload_time: .value[0].upload_time}'`

## Service-Specific Guidance

For implementation details, commands, conventions, and architecture, read:
- `frontend/AGENTS.md`
- `points-are-bad/AGENTS.md`
- `predict/AGENTS.md`
- `pab-local/AGENTS.md`
