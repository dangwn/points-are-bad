# Predict DB Integration Plan

## 1. Summary

Integrate the `predict` Streamlit dash with the existing stack by replacing CSV-based team loading with authenticated API reads from the Go service's `teams` table (`GET /admin/teams`). The dash will require in-app admin login before predictions are available, and it will expose a manual **Refresh team data** action that rebuilds `XGProvider` and `Predictor` from live DB-backed data while clearing cached predictor resources.

This approach keeps DB access centralized in the Go API, reuses current admin authorization rules, and supports the operational reality that `teams` is empty at startup and populated later.

## 2. Affected files

### Files to create

- `predict/src/predict/admin_api_client.py`
- `predict/tests/test_admin_api_client.py`

### Files to modify

- `predict/src/predict/streamlit_app.py`
- `predict/src/predict/model/xg_provider.py`
- `predict/tests/test_streamlit_app.py`
- `docker-compose.yml`
- `predict/README.md`

### Files to keep unchanged (explicitly)

- `predict/data/teams.csv` (keep in repo; no runtime fallback use)

### Files to delete

- None

## 3. Step-by-step implementation

### Step 1 - Add an API client for admin login + teams retrieval

**Files:** `predict/src/predict/admin_api_client.py`

**Changes:**

- Create a small HTTP client module dedicated to the Streamlit app's backend-side calls to the Go API.
- Implement request helpers using Python stdlib (`urllib.request`, `json`) to avoid adding dependencies.
- Add functions:
  - `login_admin(base_url: str, username: str, password: str) -> str`
    - POST to `/auth/login`.
    - Parse `access_token` from successful `202` response.
    - Raise typed errors for malformed response, `400`, `401`, or other non-success statuses.
  - `fetch_admin_teams(base_url: str, access_token: str) -> list[dict[str, object]]`
    - GET `/admin/teams` with `Authorization` header set to raw token value (matching current API behavior).
    - Validate payload is a list of objects containing `team_name`, `atk_strength`, and `def_strength`.
    - Normalize and return rows for model construction.
- Define small exception types (for example `AuthError`, `AuthorizationError`, `APIClientError`) so Streamlit can render specific user messages.

**Reasoning:**

- Keeps streamlit UI code focused on user flow while encapsulating API contract/parsing in one place.
- Reduces repeated error-handling logic and makes tests deterministic.
- Avoids direct DB coupling and follows the selected architecture (Go API as system boundary).

### Step 2 - Extend `XGProvider` to support in-memory team rows (non-file source)

**Files:** `predict/src/predict/model/xg_provider.py`

**Changes:**

- Add a new constructor/classmethod (e.g. `from_rows` or `from_teams`) that builds the provider from in-memory API rows, not files.
- Internally convert rows into the same `{team_name: Strengths}` mapping structure used today.
- Preserve existing `from_file` path for compatibility, but remove its usage from Streamlit runtime code.
- Ensure team names are normalized exactly once (lowercasing and whitespace trimming strategy remains consistent with current lookup behavior).

**Reasoning:**

- Decouples the model layer from CSV/file I/O and makes it source-agnostic.
- Supports future sources (API, fixtures, tests) without touching prediction logic.

### Step 3 - Refactor Streamlit flow to require admin login and runtime refresh

**Files:** `predict/src/predict/streamlit_app.py`

**Changes:**

- Remove CSV runtime bootstrapping from `main()`:
  - Stop calling `teams_csv_path()`/`load_team_names()` for startup data.
  - Keep any CSV-specific helpers only if still referenced by tests; otherwise remove dead code.
- Add configuration helpers:
  - `PREDICT_API_BASE_URL` env var support (default `http://localhost:8000`).
  - Optional timeout constant/helper for API calls.
- Add Streamlit session-state model:
  - `auth_token`
  - `predictor`
  - `team_names`
  - optional `last_refresh_at` / status message fields for UX.
- Add login UI section (in-dash login):
  - Username and password inputs.
  - `Login` button that calls `login_admin(...)`.
  - On success, store token in session state and immediately execute one data refresh.
  - On failure, display explicit auth error; keep prediction UI hidden.
- Add refresh UI action:
  - `Refresh team data` button visible only after successful login.
  - On click:
    - call `fetch_admin_teams(...)`;
    - if response has fewer than two teams, show warning and keep prediction disabled;
    - rebuild a **new** `XGProvider` and **new** `Predictor` from returned rows;
    - clear Streamlit resource cache globally (`st.cache_resource.clear()` or function-specific clear) before replacing cached resource;
    - update `team_names` from refreshed rows.
- Prediction UI gating:
  - Do not render active prediction controls until user is authenticated and there are at least two teams loaded.
  - Keep same simulation + best-EV controls once unlocked.
- Error behavior:
  - Handle `401/403` on refresh as expired/invalid admin session; clear auth state and require re-login.

**Reasoning:**

- Enforces the requirement that predictions are admin-authenticated in the dash.
- Supports delayed team population after startup by making refresh explicit and idempotent.
- Recreating predictor satisfies cache-reset requirement and ensures no stale grids remain.

### Step 4 - Wire container runtime to call API service by name

**Files:** `docker-compose.yml`

**Changes:**

- Add environment variable under `predict-streamlit`:
  - `PREDICT_API_BASE_URL: "http://points-are-bad:8000"`
- Add/confirm `depends_on` for `points-are-bad` on `predict-streamlit` (startup ordering only).

**Reasoning:**

- Ensures the containerized predict service can resolve the API over Docker network without local host assumptions.
- Keeps local non-container runs working via default fallback (`http://localhost:8000`).

### Step 5 - Document the new runtime behavior

**Files:** `predict/README.md`

**Changes:**

- Populate the currently empty README with concise operator guidance:
  - Predict service now reads teams from API/DB, not CSV.
  - Admin login is required in the dash.
  - Teams table can be empty on startup; use refresh after teams are loaded.
  - Mention that `predict/data/teams.csv` remains in repo for historical/dev compatibility but is not the app's runtime source of truth.

**Reasoning:**

- Prevents confusion for future contributors/operators who still see `teams.csv` present.

### Step 6 - Update and add unit tests for new auth/data path

**Files:**

- `predict/tests/test_admin_api_client.py` (new)
- `predict/tests/test_streamlit_app.py` (modify)

**Changes:**

- Add focused unit tests for API client behavior and payload validation.
- Update Streamlit unit tests to stop relying on CSV-based helpers for runtime flow.
- Add tests for helper functions used by Streamlit refresh/login orchestration (pure functions where possible).

**Reasoning:**

- Locks in API contract and error handling.
- Protects against regressions in gating logic (auth required, insufficient teams blocks prediction).

## 4. Unit tests

### A. API client tests

**File:** `predict/tests/test_admin_api_client.py`

Implement table-style tests (with `unittest` + `unittest.mock`) for:

- `login_admin` happy path:
  - API returns `202` + JSON with `access_token` string.
  - Assert function returns token.
- `login_admin` invalid credentials:
  - API returns `401`.
  - Assert typed auth exception is raised.
- `login_admin` malformed success payload:
  - Missing/empty `access_token`.
  - Assert client error exception.
- `fetch_admin_teams` happy path:
  - API returns list with expected fields.
  - Assert parsed list length and normalized values.
- `fetch_admin_teams` unauthorized:
  - API returns `401` or `403`.
  - Assert authorization exception.
- `fetch_admin_teams` malformed payload:
  - Non-list payload or missing required keys.
  - Assert validation exception.

### B. Streamlit helper logic tests

**File:** `predict/tests/test_streamlit_app.py`

Retain existing prediction behavior tests (`predict_score`, formatting, same-team validation) and add/adjust:

- Auth gate helper test:
  - When token is absent, prediction controls are marked unavailable (test via extracted pure helper/state check function).
- Team-availability gate helper test:
  - `<2` team names returns blocking message and disabled state.
- Refresh orchestration helper test:
  - Given valid team rows, returns sorted unique names and constructs predictor/provider without exception.
- Refresh failure helper test:
  - Authorization/API errors trigger state-reset instruction (or explicit return flag) requiring re-login.

### C. Optional model constructor tests (if constructor added in provider)

**File:** `predict/tests/test_streamlit_app.py` or new `predict/tests/test_xg_provider.py`

- `XGProvider.from_rows` builds teams registry correctly.
- Duplicate team names with differing case collapse to one normalized key.
- Missing/invalid numeric strengths raise validation error.

## 5. Validation plan (manual, per your preference)

Use manual validation against local Docker Compose stack.

1. Start stack: `docker compose up --build`.
2. Open Streamlit dash (`http://localhost:9000`).
3. Verify unauthenticated state:
   - Login form is shown.
   - Prediction action is unavailable before login.
4. Login with non-admin credentials:
   - Confirm login/refresh fails with authorization message.
5. Login with admin credentials:
   - Confirm authentication succeeds.
   - If teams table is empty, refresh shows "at least two teams" warning and predict stays disabled.
6. Populate teams using existing admin flow (e.g. `/admin/teams/upload` or admin UI/tools).
7. Click **Refresh team data** in dash:
   - Confirm team selectors populate from DB-backed API response.
   - Confirm prediction becomes available.
8. Run at least one standard and one best-EV prediction:
   - Confirm both complete without errors.
9. Change team strengths in DB via admin endpoint, refresh again:
   - Confirm app rebuilds provider/predictor and uses latest dataset.
10. Open a second browser session after refresh:
    - Confirm refreshed data is used there too (verifies global cache clear behavior).

---

If implementation later feels cumbersome with `/admin/teams` auth coupling, a follow-up plan can introduce a dedicated predictor-specific endpoint with stricter response schema while preserving admin authorization.
