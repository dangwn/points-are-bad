# Predict Polling Service Implementation Plan

## 1. Summary

Implement a reusable async polling service in the `predict` service so background DB polling tasks are registered declaratively instead of hardcoded as one-off loops. The new service will own both `AsyncPostgresClient` and `RabbitMQProducer`, support multiple polling tasks with per-task cadence, and execute async callbacks with typed `msgspec.Struct` results. Existing team polling will be migrated to this service with minimal behavior change, and an additional placeholder polling task for upcoming matches will be added.

This keeps the code lift small while improving extensibility (new polls can be added without changing lifecycle control flow) and aligns with SRP/OCP from `style-guides/SOLID.txt`.

## 2. Affected files

### Create

- `predict/src/predict/services/polling.py`
- `predict/src/predict/schema/upcoming_match.py`
- `predict/tests/services/test_polling_service.py`

### Modify

- `predict/src/predict/api/lifespan.py`
- `predict/src/predict/api/state.py`
- `predict/src/predict/integrations/postgres/teams_client.py`
- `predict/src/predict/schema/__init__.py`
- `predict/src/predict/services/__init__.py`

### Delete

- None.

## 3. Step-by-step implementation

### Step 1: Add a reusable polling service with typed task registration

**File(s):** `predict/src/predict/services/polling.py`

**Changes:**

- Add a generic type variable bound to `msgspec.Struct`:
  - `T = TypeVar("T", bound=msgspec.Struct)`
- Define callback and task metadata types:
  - Async callback type alias: `PollingCallback = Callable[[list[T]], Awaitable[None]]`
  - Internal task definition struct/dataclass (query, return_type, callback, cadence_seconds, name).
- Implement `PollingService` class with required attributes:
  - `postgres_client: AsyncPostgresClient`
  - `rabbitmq_producer: RabbitMQProducer`
  - internal registry for task definitions
  - internal list/map of running `asyncio.Task`s
- Implement task registration API (single method):
  - `add_task(query: str, return_type: type[T], callback: Callable[[list[T]], Awaitable[None]], cadence_seconds: int, *, name: str | None = None) -> None`
  - validate `cadence_seconds > 0`.
- Implement start/stop lifecycle methods:
  - `start()` creates one loop task per registry entry.
  - `stop()` cancels all loop tasks and awaits their termination gracefully.
- Implement internal loop behavior per task:
  - fetch typed rows via `await postgres_client.fetch_many(query, return_type=return_type)`
  - invoke `await callback(rows)`
  - sleep for `cadence_seconds`
  - re-raise `CancelledError`
  - log and continue on other exceptions (both query and callback failures)
- Keep behavior intentionally simple:
  - no built-in dedupe/change detection
  - no retry backoff
  - no jitter
  - no dynamic task removal (not required)

**Reasoning:**

- Centralizes polling loop mechanics while keeping business logic in callbacks.
- Meets your explicit API shape and async callback requirement.
- Per-task cadence enables team and upcoming-match polls without service-level branching.

### Step 2: Add an `UpcomingMatch` schema for typed match polling results

**File(s):**
- `predict/src/predict/schema/upcoming_match.py` (new)
- `predict/src/predict/schema/__init__.py`

**Changes:**

- Create `UpcomingMatch(msgspec.Struct)` with minimal fields needed for polling callback input:
  - `match_id: str`
  - `match_datetime_utc: datetime`
  - `home: str`
  - `away: str`
- Export `UpcomingMatch` from `schema/__init__.py`.

**Reasoning:**

- Keeps polling strongly typed (`return_type: T`) and avoids using dict-like rows.
- Uses existing DB column names to minimize SQL aliasing and conversion complexity.

### Step 3: Make team change detection callback-friendly and remove direct polling loop from TeamsClient

**File(s):** `predict/src/predict/integrations/postgres/teams_client.py`

**Changes:**

- Keep checksum utility and team cache behavior.
- Remove old infinite-loop method:
  - remove `update_predictor_task()` (or keep temporarily but stop using it; preferred: remove to avoid duplicate pathways).
- Add a small helper to support callback-driven change detection from externally-polled data:
  - `def should_update_teams_from_rows(self, teams: list[TeamStats]) -> bool`
  - inside helper:
    - set `_teams_cache = teams`
    - compute checksum
    - compare to `_current_checksum`
    - update checksum and return bool
- Keep `get_teams()`/`should_update_teams()` only if still used elsewhere; if no longer used after migration, remove unused methods to keep class focused.

**Reasoning:**

- Preserves existing checksum semantics with minimal lift.
- Moves loop ownership out of `TeamsClient` while retaining TeamsClient as the source of change-detection state.

### Step 4: Wire PollingService into app state and lifespan

**File(s):**
- `predict/src/predict/api/state.py`
- `predict/src/predict/api/lifespan.py`
- `predict/src/predict/services/__init__.py`

**Changes in `state.py`:**

- Replace single `polling_task: Task` state field with:
  - `polling_service: PollingService`
  - keep existing `teams_client` and `predictor`
  - optionally store `rabbitmq_producer` only if needed externally; otherwise keep it encapsulated in polling service.

**Changes in `services/__init__.py`:**

- Export `PollingService` for cleaner imports.

**Changes in `lifespan.py`:**

- Instantiate dependencies:
  - `teams_client = TeamsClient(settings.SQL_DSN)`
  - `rabbitmq_producer = RabbitMQProducer(url=settings.RABBITMQ_URL)`
  - `polling_service = PollingService(postgres_client=teams_client, rabbitmq_producer=rabbitmq_producer)`
  - `predictor = PredictionService()`
- Store in app state.
- Open DB client before starting polling:
  - `await teams_client.open()`
- Register tasks in lifespan before `yield`:
  1. **Teams task**
     - Query: existing `GET_TEAMS_QUERY`
     - Return type: `TeamStats`
     - Cadence: `settings.DB_POLL_INTERVAL_SECONDS`
     - Callback (async):
       - call `teams_client.should_update_teams_from_rows(rows)`
       - if `True`, `await predictor.update(rows, NEW_TEAMS_REASON)`
  2. **Upcoming matches task (dummy callback)**
     - Query: select upcoming matches by UTC time, ordered ascending, limit optional for safety
       - e.g. `SELECT match_id, match_datetime_utc, home, away FROM matches WHERE match_datetime_utc >= NOW() ORDER BY match_datetime_utc ASC`
     - Return type: `UpcomingMatch`
     - Cadence: use same `settings.DB_POLL_INTERVAL_SECONDS` initially (minimal lift)
     - Callback: async no-op with logging only (e.g., debug count of matches), clearly marked placeholder.
- Start all registered tasks before `yield`:
  - `await polling_service.start()`
- On shutdown after `yield`:
  - call `await polling_service.stop()` first (graceful task cancellation)
  - then close `teams_client` (and optionally close `rabbitmq_producer`; safe even if unused)

**Reasoning:**

- Matches your explicit lifecycle requirement: tasks added + started before `yield`, cancelled after `yield`.
- Keeps existing startup semantics while making task management extensible.

### Step 5: Ensure logging and error behavior remain operationally safe

**File(s):** `predict/src/predict/services/polling.py` (and optionally `lifespan.py`)

**Changes:**

- Add module logger and per-task context in log messages (`task_name`, cadence, short query label).
- Keep task loops resilient:
  - exceptions do not crash all polling
  - cancellation exits cleanly
- Ensure callbacks are awaited in-loop and errors are isolated per task iteration.

**Reasoning:**

- Mirrors prior operational posture (background loop keeps running after transient failures).
- Prevents one failing callback from bringing down the whole service lifecycle.

## 4. Unit tests

Add/update tests under `predict/tests/` only (existing project testing pattern). Since you will validate manually, tests should focus on deterministic unit behavior with mocked async dependencies.

### A. Polling service core behavior

**File:** `predict/tests/services/test_polling_service.py` (new)

**Test cases:**

1. `test_add_task_rejects_non_positive_cadence`
   - Arrange: create service with fakes/mocks.
   - Act/Assert: `cadence_seconds <= 0` raises `ValueError`.

2. `test_polling_loop_fetches_and_calls_async_callback`
   - Arrange: mock `fetch_many` to return typed rows.
   - Register one task with short cadence.
   - Act: start service, let loop tick once, stop service.
   - Assert: callback awaited with exact rows; `fetch_many` called with query + `return_type`.

3. `test_polling_loop_continues_after_callback_exception`
   - Arrange: callback raises first invocation then succeeds.
   - Act: allow at least two iterations.
   - Assert: second iteration still runs (service resilience).

4. `test_stop_cancels_running_tasks_gracefully`
   - Arrange: long-running callback or blocked sleep.
   - Act: start then stop.
   - Assert: no unhandled `CancelledError`; all internal task handles complete/cancel.

5. `test_multiple_registered_tasks_start_independently`
   - Arrange: two tasks with different callbacks.
   - Act: start/stop.
   - Assert: both callbacks invoked; one task failure does not prevent other task from running.

### B. Team change-detection helper behavior (post-refactor)

**File:** `predict/tests/integrations/postgres/test_teams_client.py` (modify)

**Add test cases for new helper (name per implementation):**

1. `test_should_update_from_rows_true_on_first_seen_checksum`
   - First input set returns `True`.

2. `test_should_update_from_rows_false_for_identical_payload`
   - Same rows (or same semantic content reordered) returns `False`.

3. `test_should_update_from_rows_true_when_team_data_changes`
   - Changed attack/defense returns `True`.

4. `test_should_update_from_rows_updates_cache`
   - Assert `.teams` cache reflects latest provided rows.

### C. Optional lifespan wiring smoke test (if test cost is low)

**File:** `predict/tests/api/test_lifespan.py` (new, optional)

**Test case:**

- `test_lifespan_registers_and_starts_polling_service`
  - Patch/mocking to avoid real DB/RabbitMQ.
  - Assert task registration called for teams and upcoming matches.
  - Assert `start()` called before `yield`, `stop()` in teardown path.

If this test becomes brittle due to framework lifecycle setup, skip it to keep lift minimal.

## 5. Validation plan

You asked for manual validation, so the primary validation path is local manual run + targeted checks.

### Automated checks

- Run unit tests:
  - `cd predict && uv run pytest tests/`
- Run formatting/lint/type checks:
  - `cd predict && uv run pre-commit run --all-files`

### Manual validation steps

1. Start dependent services (Postgres and optionally RabbitMQ for environment parity).
2. Run `predict` service:
   - `cd predict && uv run predict`
3. Confirm startup succeeds with no lifecycle errors.
4. Verify team polling path:
   - modify `teams` row(s) in DB
   - wait for one poll interval
   - confirm logs show update path executed and `/predict/status` reflects refresh metadata.
5. Verify no-op behavior on unchanged teams:
   - wait another interval without DB changes
   - confirm callback runs but predictor update is skipped by checksum logic.
6. Verify upcoming matches polling task is active:
   - ensure there are future-dated rows in `matches`
   - confirm dummy callback/log executes on cadence.
7. Verify graceful shutdown:
   - stop process (Ctrl+C)
   - confirm polling tasks cancel cleanly and service exits without task-leak warnings.

### Notes for implementer

- Keep SQL queries simple and inline for this iteration.
- Do not add new dependencies.
- Preserve existing endpoint behavior and prediction logic; this change is infrastructure refactoring plus one placeholder polling path.
