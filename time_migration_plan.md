# Time Migration Plan

## Objective

Enable day-of prediction edits by making the prediction cutoff configurable, while introducing UTC match times throughout the stack and keeping backend/frontend behavior consistent.

## Scope (Requested Items)

1. Add match time to the database.
2. Update match API contracts/endpoints to include match time.
3. Require match time when creating matches in admin UI.
4. Add a default cutoff time of `00:00` UTC in backend config, stored in-memory in the `points-are-bad` container.
5. Add admin controls in the Matches admin section to update cutoff time, backed by a new admin-only endpoint.
6. Expose cutoff time via a dedicated API config endpoint and use it in match/prediction display logic with current UTC time.
7. Store all times in UTC.

## Core Design Decisions

### Time representation

- Keep existing `match_date` (`YYYY-MM-DD`) and add `match_time_utc` (`HH:MM`) for kickoff time.
- Store `match_time_utc` in Postgres as `TIME` and treat it as UTC by contract.
- Use explicit `_utc` field names in API payloads to avoid timezone ambiguity.

### Cutoff representation

- Use `prediction_cutoff_time_utc` in `HH:MM` 24-hour format.
- Initialize from env/config with default `00:00`.
- Store runtime value in-memory on API process state (not persisted in DB).
- Validate format server-side (`00:00` through `23:59`).

### Cutoff source of truth

- Use a dedicated runtime config endpoint as source of truth (not session payload, not JWT claims).
- Recommended read endpoint: `GET /prediction/config` returning `prediction_cutoff_time_utc`.
- Recommended write endpoint: `PUT /admin/matches/cutoff` (admin-only).
- Frontend reads cutoff from the config endpoint and caches it with React Query.

### Lock window logic (shared rule)

For each match, compute in UTC:

- `match_start = match_date + match_time_utc`
- `day_cutoff = match_date + prediction_cutoff_time_utc`
- `lock_at = min(match_start, day_cutoff)`

Prediction is editable only when `now_utc < lock_at`.

This preserves the new configurable daily cutoff and also prevents edits after kickoff if a match starts before cutoff.

## Backend Plan (Go API)

### 1) Database schema update (fresh rebuild)

#### Schema changes

- Add `match_time_utc TIME` to `matches`.
- Set `NOT NULL` with default-compatible create-time behavior for a fresh schema.
- Add index support for ordering/filtering by date+time as needed (for example `(match_date, match_time_utc)`).

#### Files to update

- `pab-local/tables_create.sql`
- No backfill/migration script required because deployment rebuilds the DB from scratch.

### 2) Match schema/contracts

- Update backend schema structs to include `match_time_utc`:
  - `internal/db/schema/match.go`
  - transitively impacts `schema.UserPredictionWithMatch` via embedded `Match`
- Ensure JSON and Swagger contracts include new field for:
  - `GET /match`
  - `GET /match/full`
  - `POST /match`
  - `PUT /match`
  - `GET /prediction` (nested `match` payload)
- Regenerate swagger docs after handler/type updates.

### 3) Config + in-memory cutoff state

- Add config key with default:
  - `PREDICTION_CUTOFF_TIME_UTC=00:00`
  - in `points-are-bad/config/app.go`
- Add runtime in-memory cutoff state on API object (thread-safe read/write, e.g. mutex-protected string or parsed minutes).
  - likely on `internal/platform/PABApi`
- Initialize runtime cutoff from config during API startup.

### 4) New admin-only cutoff endpoint

- Add endpoint (recommended): `PUT /admin/matches/cutoff`
- Request body:

```json
{
  "prediction_cutoff_time_utc": "14:30"
}
```

- Response body:

```json
{
  "prediction_cutoff_time_utc": "14:30"
}
```

- Enforce admin auth with existing `IsCurrentUserAdmin` flow.
- Validate `HH:MM` format and return `400` on invalid input.
- Update router registration in `gateway/router.go`.
- Add Swagger annotation and response type in `gateway/openapitypes.go` (or schema package).

### 5) Public cutoff config read endpoint

- Add endpoint (recommended): `GET /prediction/config`.
- Response body:

```json
{
  "prediction_cutoff_time_utc": "14:30"
}
```

- Keep this endpoint decoupled from auth session payloads.
- Do not add cutoff to JWT claims or `/auth/display`.

### 6) Backend enforcement for prediction updates

- Update prediction update flow to enforce lock rule server-side (not only UI):
  - `gateway/predictionhandlers.go`
  - `internal/db/prediction.go` (join predictions->matches and evaluate lock window)
- Reject locked edits with a clear status (`409 Conflict` recommended) and deterministic behavior.

This prevents bypass via direct API calls.

### 7) Match-day selection consistency

- Update `GetMatchDaySelection` logic to use UTC `now` + cutoff rule so selected/current/next matchday aligns with what UI considers editable/upcoming.
- Revisit cache key construction in `getCurrentNextMatchDayHandler` to include cutoff value or ensure cache invalidation so cutoff updates are reflected quickly.

## Frontend Plan (Next.js)

### 1) Type and contract updates

- Add `match_time_utc` to:
  - `frontend/src/types/match.ts`
  - nested match type in `frontend/src/types/predictions.ts`
- Add `prediction_cutoff_time_utc` to:
  - `frontend/src/types/user.ts`

### 2) API client updates

- Match admin requests include `match_time_utc` on create/update:
  - `frontend/src/lib/adminRequests.ts`
- Add request helpers for cutoff config:
  - `GET /prediction/config`
  - `PUT /admin/matches/cutoff`
  - likely in `frontend/src/lib/requests.ts` and `frontend/src/lib/adminRequests.ts`

### 3) Admin Matches UI changes

- In `frontend/src/modules/admin/MatchAdmin.tsx`:
  - Add required `time` input (`type='time'`) for create modal.
  - Add editable `time` input in edit modal.
  - Add match time column in table.
  - Validate non-empty time before submit.
- Add top-section cutoff management UI in Matches admin view:
  - Current cutoff display/input (UTC label).
  - Save action calling new admin endpoint.
  - Success/error toast messaging.
- Style updates in `frontend/src/styles/admin/MatchAdmin.module.css`.

### 4) Endpoint-driven cutoff usage in display components

- Stop using static frontend env cutoff for behavior.
- Fetch cutoff from `GET /prediction/config` and use it as shared app state (React Query cache).
- Add shared UTC helper utility (for example `src/lib/predictionWindow.ts`) to:
  - parse `match_date`, `match_time_utc`, and `prediction_cutoff_time_utc`
  - compute editable/locked state using current UTC
- Use helper in components that partition or label upcoming vs locked/past:
  - `frontend/src/modules/predictions/PredictionsPage.tsx`
  - `frontend/src/modules/index/HomePage.tsx` / `UpcomingMatches.tsx`
  - any other match/prediction views relying on date-only comparisons

### 5) Rules/UX text updates

- Update rules page to show dynamic cutoff from config endpoint (`prediction_cutoff_time_utc`) instead of static env text:
  - `frontend/src/modules/rules/RulesPage.tsx`
- Keep UTC explicitly visible in labels/tooltips.

## Deployment and Migration Sequence

1. **DB first**: update `pab-local/tables_create.sql` and rebuild DB with `match_time_utc` included.
2. **Backend deploy**:
   - return/accept `match_time_utc`
   - expose cutoff via config endpoint
   - add admin cutoff endpoint
   - enforce prediction lock server-side
3. **Frontend deploy**:
   - require match time in admin UI
   - add cutoff editor UI
   - switch display logic to session-driven cutoff + UTC helper
4. **Post-deploy validation**:
   - create/edit match with time
   - update cutoff as admin
   - verify day-of prediction behavior before/after cutoff

## Test Plan

### Backend

- Unit tests for:
  - cutoff time validation parser
  - lock window calculations in UTC
  - prediction update rejection for locked matches
- Integration test updates in `scripts/integration_test.py`:
  - include `match_time_utc` in match create/update payloads
  - assert `GET /prediction/config` returns `prediction_cutoff_time_utc`
  - add admin cutoff endpoint auth/validation/success cases

### Frontend

- Type-check and lint (`npm run build`, `npm run lint` in `frontend/`).
- Manual verification:
  - admin cannot create match without time
  - cutoff update reflects immediately in UI behavior
  - predictions switch between editable/results correctly at UTC boundaries

## Operational Notes

- Because cutoff is in-memory only, restart resets to env default (`00:00`) unless admin updates it again.
- Document new env var in local/prod deployment docs (`docker-compose.yml`, `pab-local` docs/env templates as needed).
- Keep all client labels explicit with `UTC` to avoid user confusion.
