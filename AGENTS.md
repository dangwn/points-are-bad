# AGENTS.md

## Top-Level Overview

This repository contains multiple services and environments for Points Are Bad:
- `frontend/`: Next.js frontend application.
- `points-are-bad/`: Go API service.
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

## Service-Specific Guidance

For implementation details, commands, conventions, and architecture, read:
- `frontend/AGENTS.md`
- `points-are-bad/AGENTS.md`
- `pab-local/AGENTS.md`
