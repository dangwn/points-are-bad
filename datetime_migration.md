# Datetime Migration Plan (UTC Storage, Local Display)

## Objective

Migrate Points Are Bad from split date/time fields (`match_date`, `match_time_utc`) to a single UTC datetime field across:

- Database schema (`pab-local/`)
- Go API (`points-are-bad/`)
- Frontend UI (`frontend/`)
- Contracts/docs/integration tests

The frontend must keep showing dates/times in the user's local timezone.

---

## Contract Decision (Breaking Change)

Use one canonical field everywhere:

- `match_datetime_utc` as an RFC3339 datetime string (example: `2026-06-15T18:30:00Z`) in API JSON.
- `TIMESTAMPTZ` in Postgres (`matches.match_datetime_utc`).

Notes:

- This is a breaking API change for match payloads.
- Keep `start_date` / `end_date` query params for `GET /match` and `GET /match/full` for compatibility and UX, but map them to UTC datetime range boundaries in backend logic.
- Prediction cutoff remains time-of-day config (`prediction_cutoff_time_utc`) unless explicitly changed in a separate scope.

---

## Implementation Steps (Agent-Friendly)

## Step 1 - Database Schema Migration (Agent DB)

### Scope

- Update `pab-local/tables_create.sql`:
  - Replace `match_date DATE` + `match_time_utc TIME` with `match_datetime_utc TIMESTAMPTZ NOT NULL`.
  - Replace indexes:
    - remove date/time composite index
    - add `idx_matches_match_datetime_utc` on `match_datetime_utc`

### Files

- `pab-local/tables_create.sql`

### Acceptance Criteria

- New containers initialize successfully with new schema.
- `matches` table contains one datetime column only for kickoff timestamp.

### Dependency

- None (can start immediately).

---

## Step 2 - API Model + DB Query Refactor (Agent API-Core)

### Scope

- Refactor schema types to replace split fields with one datetime field:
  - `internal/db/schema/match.go`
  - `internal/db/schema/prediction.go` nested match payloads
- Update DB operations to use `match_datetime_utc`:
  - ordering
  - filtering
  - joins and selected fields
- Refactor date-range filtering helper to translate `start_date`/`end_date` into UTC datetime boundaries:
  - start bound: `YYYY-MM-DDT00:00:00Z` inclusive
  - end bound: next-day midnight exclusive

### Files (expected)

- `points-are-bad/internal/db/schema/match.go`
- `points-are-bad/internal/db/schema/date.go` (or adjacent range helper usage)
- `points-are-bad/internal/db/match.go`
- `points-are-bad/internal/db/matchutils.go`
- `points-are-bad/internal/db/prediction.go`
- `points-are-bad/internal/db/points.go`
- `points-are-bad/internal/db/matchutils_test.go`

### Acceptance Criteria

- API compiles.
- Query behavior for `start_date`/`end_date` remains functionally equivalent from client perspective.
- Match listing and prediction joins are sorted by kickoff datetime.

### Dependency

- Step 1.

---

## Step 3 - API Handlers + Time Logic (Agent API-Time)

### Scope

- Update match handlers to consume/return `match_datetime_utc`.
- Remove old split-field normalization path (`NormalizeHHMM` usage for match kickoff).
- Update prediction lock computation to use match kickoff datetime + cutoff time-of-day UTC.
- Keep lock semantics unchanged:
  - lock at earlier of kickoff datetime and same-day cutoff datetime (UTC date from kickoff).

### Files (expected)

- `points-are-bad/gateway/matchhandlers.go`
- `points-are-bad/gateway/predictionhandlers.go`
- `points-are-bad/internal/shared/timeutil/timeofday.go`
- any new/updated unit test files under `points-are-bad/internal/shared/timeutil/`

### Acceptance Criteria

- `go test ./...` passes.
- Invalid/malformed datetime payloads return `400`.
- Prediction lock behavior remains consistent for pre/post cutoff and kickoff scenarios.

### Dependency

- Step 2.

---

## Step 4 - Swagger + API Contracts (Agent API-Docs)

### Scope

- Update swagger annotations/types to emit `match_datetime_utc`.
- Regenerate swagger artifacts.

### Files

- `points-are-bad/docs/docs.go`
- `points-are-bad/docs/swagger.json`
- `points-are-bad/docs/swagger.yaml` (if generated in this repo)

### Acceptance Criteria

- Swagger definitions for `schema.Match` and `schema.MatchInfo` no longer include `match_date`/`match_time_utc`.
- They include `match_datetime_utc` only.

### Dependency

- Step 3.

---

## Step 5 - Frontend Type + Data Utility Refactor (Agent FE-Core)

### Scope

- Replace split match fields with one UTC datetime field in TS types.
- Refactor all local-time display helpers to consume a single UTC datetime string.
- Refactor prediction edit-window logic to use one datetime field.

### Files (expected)

- `frontend/src/types/match.ts`
- `frontend/src/types/predictions.ts`
- `frontend/src/lib/change.ts`
- `frontend/src/lib/predictionWindow.ts`
- `frontend/src/lib/requests.ts`
- `frontend/src/lib/adminRequests.ts`

### Acceptance Criteria

- `npm --prefix frontend run lint` passes.
- `npm --prefix frontend run build` passes.
- User-facing pages still show local date/time correctly.

### Dependency

- Step 3 (for final API field names).

---

## Step 6 - Frontend UI Updates (Agent FE-UI)

### Scope

- Update affected components to read/render `match_datetime_utc`.
- Admin match create/edit UI should use one local datetime control (`datetime-local`) and convert to UTC before API submit.
- Keep user-facing display in local timezone.

### Files (expected)

- `frontend/src/modules/admin/MatchAdmin.tsx`
- `frontend/src/modules/index/UpcomingMatches.tsx`
- `frontend/src/modules/predictions/PredictionsTable.tsx`
- `frontend/src/modules/predictions/ResultsTable.tsx`
- `frontend/src/modules/predictions/PredictionsPage.tsx`
- `frontend/src/modules/index/HomePage.tsx`

### Acceptance Criteria

- Admin can create/update matches with single datetime input.
- Fixtures/predictions/results still show correct local date/time.
- No remaining runtime references to `match_date` or `match_time_utc` in frontend source.

### Dependency

- Step 5.

---

## Step 7 - Integration Test Migration (Agent QA)

### Scope

- Update `scripts/integration_test.py` for new match payload/response contract:
  - send `match_datetime_utc`
  - assert response contains `match_datetime_utc`
  - remove assertions tied to `match_time_utc`
- Keep existing endpoint coverage and auth/permission checks.

### Files

- `scripts/integration_test.py`

### Acceptance Criteria

- Integration script passes against migrated stack.

### Dependency

- Steps 1-6.

---

## Step 8 - End-to-End Validation + Cleanup (Agent Integrator)

### Scope

- Run required validation flow from repo root:
  - `docker compose up --build -d`
  - `docker compose ps --services --status running`
  - `uv run --with requests python scripts/integration_test.py`
- Teardown/prune:
  - `docker compose down -v --remove-orphans`
  - `docker system prune -af`
  - `docker volume prune -f`

### Acceptance Criteria

- All services required for tests are healthy/running.
- Integration script prints full pass.
- No leftover split-field references in API/frontend contracts.

### Dependency

- Steps 1-7.

---

## Parallelization Guide

- Step 1 must land first.
- Steps 2 and 3 are sequential (shared backend contracts).
- Step 4 follows Step 3.
- Steps 5 and 6 are sequential in frontend due shared types/helpers.
- Step 7 after backend+frontend contract is stable.
- Step 8 final validation only.

---

## Definition of Done

- Database schema uses `match_datetime_utc TIMESTAMPTZ` only.
- API payloads and responses use only `match_datetime_utc` for match kickoff.
- Swagger reflects new contract.
- Frontend displays local date/time from UTC datetimes and admin creates/edits via single datetime control.
- Integration tests updated and passing on dockerized local stack.
