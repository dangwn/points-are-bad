# Prediction Cutoff Migration Plan

## Summary

Replace the current "single daily cutoff time" model with a "per-match relative cutoff" model. Instead of one global HH:MM time after which all same-day predictions lock, predictions will lock N hours before each match's kickoff time. The lead-time (default 4 hours) remains configurable by admins.

---

## Current Design

| Layer | Mechanism |
|-------|-----------|
| **Config** | `PREDICTION_CUTOFF_TIME_UTC` env var (default `"00:00"`) — a fixed HH:MM value |
| **Backend in-memory** | `PABApi.predictionCutoffTimeUTC` (string, HH:MM) with RWMutex |
| **Lock logic** | `timeutil.PredictionLockTimeUTC(matchDateTimeUTC, cutoffTimeUTC)` — builds a same-day timestamp from the cutoff HH:MM, returns `min(dayCutoff, matchKickoff)` |
| **API config endpoint** | `GET /prediction/config` returns `{ "prediction_cutoff_time_utc": "HH:MM" }` |
| **Admin update endpoint** | `PUT /admin/matches/cutoff` accepts `{ "prediction_cutoff_time_utc": "HH:MM" }` |
| **Frontend lock check** | `isPredictionEditableUTC(match, predictionCutoffTimeUTC, now)` — mirrors backend logic |
| **Frontend admin UI** | Time picker for the global cutoff (converted to/from local time) |
| **Rules page** | Displays "Predictions lock at {localTime}" |

---

## Target Design

| Layer | New Mechanism |
|-------|---------------|
| **Config** | `PREDICTION_CUTOFF_HOURS_BEFORE` env var (default `4`) — an integer representing hours before kickoff |
| **Backend in-memory** | `PABApi.predictionCutoffHoursBefore` (int) with RWMutex |
| **Lock logic** | `timeutil.PredictionLockTimeUTC(matchDateTimeUTC, cutoffHoursBefore)` — returns `matchDateTimeUTC - cutoffHoursBefore` |
| **API config endpoint** | `GET /prediction/config` returns `{ "prediction_cutoff_hours_before": 4 }` |
| **Admin update endpoint** | `PUT /admin/matches/cutoff` accepts `{ "prediction_cutoff_hours_before": 4 }` |
| **Frontend lock check** | `isPredictionEditableUTC(match, cutoffHoursBefore, now)` — `matchKickoff - hours > now` |
| **Frontend admin UI** | Numeric input for hours before kickoff |
| **Rules page** | Displays "Predictions lock {N} hours before each match" |

---

## Implementation Steps

### 1. Backend — Config Layer

**File:** `points-are-bad/config/app.go`

- Replace `PredictionCutoffTimeUTC string` with `PredictionCutoffHoursBefore int`.
- Default value: `4`.
- Use `functools.GetEnv("PREDICTION_CUTOFF_HOURS_BEFORE", 4)`.
- Remove the `PREDICTION_CUTOFF_TIME_UTC` variable.

**File:** `points-are-bad/internal/platform/config.go`

- In `PABConfig`, replace `PredictionCutoffTimeUTC string` with `PredictionCutoffHoursBefore int`.
- In `Validate()`:
  - Remove `timeutil.NormalizeHHMM` call.
  - Add validation: `if c.PredictionCutoffHoursBefore < 0 { return error }`.

**File:** `points-are-bad/main.go`

- Update `pabConfig` initialization: replace `PredictionCutoffTimeUTC: config.PredictionCutoffTimeUTC` with `PredictionCutoffHoursBefore: config.PredictionCutoffHoursBefore`.

---

### 2. Backend — API Struct

**File:** `points-are-bad/internal/platform/api.go`

- Replace struct field `predictionCutoffTimeUTC string` with `predictionCutoffHoursBefore int`.
- Rename mutex to `predictionCutoffMu` (keep as-is, it's already named that).
- Replace getter/setter:
  ```go
  func (p *PABApi) GetPredictionCutoffHoursBefore() int {
      p.predictionCutoffMu.RLock()
      defer p.predictionCutoffMu.RUnlock()
      return p.predictionCutoffHoursBefore
  }

  func (p *PABApi) SetPredictionCutoffHoursBefore(hours int) {
      p.predictionCutoffMu.Lock()
      p.predictionCutoffHoursBefore = hours
      p.predictionCutoffMu.Unlock()
  }
  ```
- Remove `GetPredictionCutoffTimeUTC()` and `SetPredictionCutoffTimeUTC()`.

**File:** `points-are-bad/internal/platform/factory.go` (or wherever `FromConfig` initializes the field)

- Set `predictionCutoffHoursBefore` from `pabConfig.PredictionCutoffHoursBefore`.

---

### 3. Backend — Time Utility

**File:** `points-are-bad/internal/shared/timeutil/timeofday.go`

- Replace `PredictionLockTimeUTC` signature:
  ```go
  func PredictionLockTimeUTC(matchDateTimeUTC time.Time, cutoffHoursBefore int) (time.Time, error) {
      if matchDateTimeUTC.IsZero() {
          return time.Time{}, fmt.Errorf("match_datetime_utc is required")
      }
      return matchDateTimeUTC.UTC().Add(-time.Duration(cutoffHoursBefore) * time.Hour), nil
  }
  ```
- Replace `IsPredictionLockedUTC` signature:
  ```go
  func IsPredictionLockedUTC(nowUTC time.Time, matchDateTimeUTC time.Time, cutoffHoursBefore int) (bool, error) {
      lockAt, err := PredictionLockTimeUTC(matchDateTimeUTC, cutoffHoursBefore)
      if err != nil {
          return false, err
      }
      return !nowUTC.UTC().Before(lockAt), nil
  }
  ```
- Remove `NormalizeHHMM` and `parseHHMMOrHHMMSS` (check for other callers first — if `NormalizeHHMM` is used elsewhere, keep it; otherwise remove).

**Tests:** Create or update `points-are-bad/internal/shared/timeutil/timeofday_test.go` with cases:
- Match at 15:00, cutoff 4h → lock at 11:00.
- Match at 02:00, cutoff 4h → lock at 22:00 previous day.
- `cutoffHoursBefore = 0` → lock at kickoff.
- Zero match time → error.

---

### 4. Backend — Schema / Response Types

**File:** `points-are-bad/internal/db/schema/predictionconfig.go`

- Replace struct:
  ```go
  type PredictionCutoffConfig struct {
      PredictionCutoffHoursBefore int `json:"prediction_cutoff_hours_before"`
  }
  ```

---

### 5. Backend — Handlers

**File:** `points-are-bad/gateway/predictionhandlers.go`

- `getPredictionConfigHandler`: Return `PredictionCutoffConfig{PredictionCutoffHoursBefore: p.GetPredictionCutoffHoursBefore()}`.
- `splitPredictionsByMatchDay`: Change parameter from `cutoffTimeUTC string` to `cutoffHoursBefore int`. Update the `timeutil.IsPredictionLockedUTC` call.
- `getPlayerPredictionsByMatchDayHandler`: Pass `p.GetPredictionCutoffHoursBefore()` instead of `p.GetPredictionCutoffTimeUTC()`.
- `updatePlayerPredictionsHandler`: Replace `cutoff := p.GetPredictionCutoffTimeUTC()` with `cutoff := p.GetPredictionCutoffHoursBefore()`.
- `predictionLockedAt`: Change parameter from `cutoffTimeUTC string` to `cutoffHoursBefore int`. Update `timeutil.IsPredictionLockedUTC` call.

**File:** `points-are-bad/gateway/adminhandlers.go`

- `updatePredictionCutoffTimeHandler`:
  - Rename to `updatePredictionCutoffHandler`.
  - Bind `PredictionCutoffConfig` (new struct with int field).
  - Validate: `hours >= 0`.
  - Call `p.SetPredictionCutoffHoursBefore(payload.PredictionCutoffHoursBefore)`.
  - Return the updated config as JSON.
  - Update Swagger annotations.

**File:** `points-are-bad/gateway/matchhandlers.go`

- `getCurrentNextMatchDayHandler`:
  - Replace `cutoffTimeUTC := p.GetPredictionCutoffTimeUTC()` with `cutoffHours := p.GetPredictionCutoffHoursBefore()`.
  - Update cache key to include `cutoffHours` (as string via `strconv.Itoa`).
  - Pass `cutoffHours` to `GetMatchDaySelection`.

**File:** `points-are-bad/internal/db/match.go`

- `GetMatchDaySelection`: Change parameter from `cutoffTimeUTC string` to `cutoffHoursBefore int`. Update internal `timeutil.IsPredictionLockedUTC` call.

---

### 6. Backend — Swagger

After all handler changes, regenerate docs:
```bash
cd points-are-bad && swag init -g main.go -o docs
```

---

### 7. Frontend — Types

**File:** `frontend/src/types/config.ts`

- Replace:
  ```typescript
  export type PredictionCutoffConfig = {
    prediction_cutoff_hours_before: number;
  };
  ```

---

### 8. Frontend — Prediction Window Logic

**File:** `frontend/src/lib/predictionWindow.ts`

- Replace entire file:
  ```typescript
  type MatchDateTime = {
    match_datetime_utc: string;
  };

  const getPredictionLockTimeUTC = (match: MatchDateTime, cutoffHoursBefore: number): Date => {
    const matchStartUTC = new Date(match.match_datetime_utc);
    if (Number.isNaN(matchStartUTC.getTime())) {
      throw new Error('Invalid UTC datetime value');
    }
    return new Date(matchStartUTC.getTime() - cutoffHoursBefore * 60 * 60 * 1000);
  };

  export const isPredictionEditableUTC = (
    match: MatchDateTime,
    cutoffHoursBefore: number,
    nowUTC: Date = new Date()
  ): boolean => {
    const lockTime = getPredictionLockTimeUTC(match, cutoffHoursBefore);
    return nowUTC.getTime() < lockTime.getTime();
  };
  ```

---

### 9. Frontend — API Requests

**File:** `frontend/src/lib/requests.ts`

- `getPredictionConfig`: No URL change needed — response shape changes automatically via the type.

**File:** `frontend/src/lib/adminRequests.ts`

- `getPredictionConfig`: Same as above.
- `updatePredictionCutoffTime`: Rename to `updatePredictionCutoff`. Change body:
  ```typescript
  export const updatePredictionCutoff = async (
    cutoffHoursBefore: number
  ): Promise<PredictionCutoffConfig> => {
    const accessToken = getAccessToken();
    const response = await fetch(`${API_HOST}/admin/matches/cutoff`, {
      method: 'PUT',
      headers: {
        Authorization: `${accessToken}`,
        'Content-Type': 'application/json',
        accept: 'application/json',
      },
      body: JSON.stringify({
        prediction_cutoff_hours_before: cutoffHoursBefore,
      }),
      credentials: 'include',
    });

    if (!response.ok) {
      if (response.status === 400) {
        throw new Error('Cutoff hours must be a non-negative integer');
      }
      if (response.status === 401) {
        throw new Error('Admin access required');
      }
      throw new Error('Could not update prediction cutoff');
    }

    return response.json();
  };
  ```

---

### 10. Frontend — HomePage

**File:** `frontend/src/modules/index/HomePage.tsx`

- Change:
  ```typescript
  const predictionCutoffTimeUTC: string = predictionConfigQuery.data?.prediction_cutoff_time_utc || '00:00';
  ```
  to:
  ```typescript
  const cutoffHoursBefore: number = predictionConfigQuery.data?.prediction_cutoff_hours_before ?? 4;
  ```
- Update filter:
  ```typescript
  const editableUpcomingMatches = upcomingMatches.filter((match) =>
    isPredictionEditableUTC(match, cutoffHoursBefore, nowUTC)
  );
  ```

---

### 11. Frontend — Admin Cutoff UI

**File:** `frontend/src/modules/admin/MatchAdmin.tsx`

- Remove state: `predictionCutoffTime` (the local time string).
- Add state: `predictionCutoffHours` (number, default `4`).
- Remove imports: `toLocalTimeInputFromUTC`, `toUTCTimeFromLocalInput`, `toLocalTimeOfDayFromUTC` (if no longer used elsewhere in this file — `toLocalTimeOfDayFromUTC` is used for match display so keep if needed).
- Remove import of `updatePredictionCutoffTime`, add `updatePredictionCutoff`.
- Update `useEffect` that sets initial cutoff from config:
  ```typescript
  useEffect(() => {
    if (predictionConfig?.prediction_cutoff_hours_before !== undefined) {
      setPredictionCutoffHours(predictionConfig.prediction_cutoff_hours_before);
    }
  }, [predictionConfig]);
  ```
- Update `handleUpdatePredictionCutoff`:
  ```typescript
  const handleUpdatePredictionCutoff = async () => {
    if (predictionCutoffHours < 0 || !Number.isInteger(predictionCutoffHours)) {
      setPredictionCutoffError('Hours must be a non-negative whole number.');
      return;
    }
    try {
      const updatedConfig = await updatePredictionCutoff(predictionCutoffHours);
      setPredictionCutoffHours(updatedConfig.prediction_cutoff_hours_before);
      setPredictionCutoffError('');
      setIsCutoffEditing(false);
      showToast(`Predictions now lock ${updatedConfig.prediction_cutoff_hours_before}h before kickoff.`);
    } catch (e: any) {
      setPredictionCutoffError(e?.message || 'Could not update prediction cutoff.');
    }
  };
  ```
- Update JSX display section — replace time picker with numeric input:
  ```tsx
  {/* Display mode */}
  <span className={styles.cutoffValue}>
    {predictionConfig?.prediction_cutoff_hours_before ?? '--'}h before kickoff
  </span>

  {/* Edit mode */}
  <input
    className={styles.cutoffInput}
    type="number"
    min="0"
    step="1"
    value={predictionCutoffHours}
    onKeyDown={preventNonIntegerInput}
    onChange={(e) => {
      setPredictionCutoffHours(Number(e.target.value));
      setPredictionCutoffError('');
    }}
  />
  <span>hours before kickoff</span>
  ```

---

### 12. Frontend — Rules Page

**File:** `frontend/src/modules/rules/RulesPage.tsx`

- Replace:
  ```typescript
  const predictionCutoffTimeUTC: string = data?.prediction_cutoff_time_utc || '00:00';
  const predictionCutoffTimeLocal: string = toLocalTimeOfDayFromUTC(predictionCutoffTimeUTC);
  ```
  with:
  ```typescript
  const cutoffHoursBefore: number = data?.prediction_cutoff_hours_before ?? 4;
  ```
- Update display text:
  ```tsx
  <li>
    Predictions lock <strong>{cutoffHoursBefore} hours</strong> before each match kicks off.
  </li>
  ```
- Remove import of `toLocalTimeOfDayFromUTC` from `@/lib/change` (if no longer used in this file).

---

### 13. Frontend — Predictions Page

**File:** `frontend/src/modules/predictions/PredictionsPage.tsx` (if it uses the cutoff config)

- Check if `isPredictionEditableUTC` is used. If so, update the parameter from string to number.
- Search for any other component that imports from `predictionWindow.ts` or reads `prediction_cutoff_time_utc` and update accordingly.

---

### 14. Cleanup

- **Remove dead code**: If `parseTimeToHourMinute` and `parseUTCDateTime` in `predictionWindow.ts` are the only time-parsing utilities, they can be removed.
- **Remove unused imports**: After updating MatchAdmin, check if `toLocalTimeInputFromUTC`, `toUTCTimeFromLocalInput` are still used. Remove if not.
- **Remove `NormalizeHHMM`**: If no other callers exist in the backend, remove from `timeutil/timeofday.go`.
- **Environment variable**: Remove `PREDICTION_CUTOFF_TIME_UTC` from any `.env` files, docker-compose, or deployment configs. Add `PREDICTION_CUTOFF_HOURS_BEFORE=4`.

---

### 15. Local Dev Environment

**File:** `pab-local/` (docker-compose or env files)

- Replace any `PREDICTION_CUTOFF_TIME_UTC` variable with `PREDICTION_CUTOFF_HOURS_BEFORE=4`.

---

## Testing

### Backend Unit Tests
- `timeutil` package: Test `PredictionLockTimeUTC` and `IsPredictionLockedUTC` with new int parameter.
- `predictionhandlers`: Verify that `splitPredictionsByMatchDay` correctly splits based on hours-before logic.

### Integration Tests
- `scripts/integration_test.py`: Update any test that exercises prediction submission timing or reads config.

### Frontend Manual Tests
- Verify admin can set cutoff hours and value persists.
- Verify predictions lock correctly relative to each match's kickoff time.
- Verify rules page displays the new wording.
- Verify home page only shows editable matches that are >N hours from kickoff.
- Edge case: match at 02:00 UTC with 4h cutoff → locks at 22:00 UTC previous day.

---

## Migration Risk

This is a **non-breaking deployment** if backend and frontend are deployed together. The config endpoint response shape changes, so if the frontend is deployed before the backend (or vice-versa), the cutoff UI will briefly malfunction. Deploy both simultaneously or backend-first with a brief window where the frontend may show `--` for the cutoff value (safe, non-destructive).

The in-memory config has no database persistence, so there is no schema migration required. After deployment, an admin must set the desired cutoff hours via the admin console (it will default to 4 hours from the env var).
