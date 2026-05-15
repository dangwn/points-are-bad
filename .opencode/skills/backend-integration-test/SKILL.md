---
name: backend-integration-test
description: Deploy docker compose stack, run integration tests, teardown and prune
compatibility: opencode
---

Use this skill when the user asks to validate the full stack end-to-end with Docker Compose and the integration test script.

Repository assumptions:
- Docker Compose file is at repo root: `docker-compose.yml`
- Integration script is at `scripts/integration_test.py`
- Required running services are: `postgres`, `redis`, `adminer`, `points-are-bad`

## Required workflow

1) Start stack in detached mode and force build of API image:

```bash
docker compose up --build -d
```

2) Verify services appear within 60 seconds.

- Poll every 3 seconds for up to 60 seconds.
- Success condition: all required **service names** are running.
- Do **not** validate by container names (for example `points-are-bad-1`), because Compose container names may be suffixed (like `-1`, `-2`) and vary by environment.
- Use:

```bash
docker compose ps --services --status running
```

- Compare this output against the required service names (`postgres`, `redis`, `adminer`, `points-are-bad`).
- Optional debug output when verification fails:

```bash
docker compose ps
```

- If timeout is reached, **fast fail** and run forced teardown:

```bash
docker compose down -v --remove-orphans
docker system prune -af
docker volume prune -f
```

Then stop and report which services were missing.

Example resilient verification loop:

```bash
required_services=(postgres redis adminer points-are-bad)
running_services=""

for _ in {1..20}; do
  running_services="$(docker compose ps --services --status running)"

  missing=0
  for service in "${required_services[@]}"; do
    if ! printf '%s\n' "$running_services" | grep -qx "$service"; then
      missing=1
      break
    fi
  done

  if [ "$missing" -eq 0 ]; then
    break
  fi

  sleep 3
done

if [ "$missing" -ne 0 ]; then
  echo "Missing services after 60s. Running teardown/prune."
  docker compose ps
  docker compose down -v --remove-orphans
  docker system prune -af
  docker volume prune -f
  exit 1
fi
```

3) Seed the database with test data.

Once all services are healthy, run the seed script to populate the database so integration tests return meaningful results:

```bash
uv run --with requests python scripts/seed_integration_data.py
```

If seeding fails, report the error, run forced teardown, and stop.

4) Run integration tests with `uv`.

This workflow **requires** `uv` to be installed. Fast fail if it is missing:

```bash
command -v uv >/dev/null 2>&1 || {
  echo "uv is required to run integration tests. Install it from https://docs.astral.sh/uv/" >&2
  docker compose down -v --remove-orphans
  docker system prune -af
  docker volume prune -f
  exit 1
}
```

Run the script via `uv` and inject `requests` with `--with`:

```bash
uv run --with requests python scripts/integration_test.py
```

5) Always teardown and prune after tests (pass or fail):

```bash
docker compose down -v --remove-orphans
docker system prune -af
docker volume prune -f
```

## Reporting requirements

- Always report:
  - whether stack startup verification passed
  - whether integration script passed
  - test command exit code
- If tests fail, report key errors from integration test output (status mismatches, endpoint names, assertion messages).
- If startup fails, report missing services and the timeout reached.

## Execution notes

- Run from repository root.
- Treat cleanup as mandatory and best-effort; report cleanup command failures separately.
- Do not skip teardown/prune even when earlier steps fail.
