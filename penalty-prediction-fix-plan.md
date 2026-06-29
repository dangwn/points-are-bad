# Penalty Prediction `+1` Bug Fix Plan

## What is broken

Users can get a `+1` penalty-point for matches with penalties enabled even when they intended to predict correctly (especially when predicting **no penalties**).

## Root causes

### 1) Frontend stores `null` for unchecked penalty predictions

- File: `frontend/src/modules/predictions/PredictionsTable.tsx`
- The checkbox renders unchecked when `prediction.penalties` is `null` (`checked={prediction.penalties ?? false}`), but if the user never toggles it, the value stays `null`.
- That means a valid "no penalties" prediction is often sent to the API as `null` instead of `false`.

### 2) Frontend results view treats `null` as wrong

- File: `frontend/src/modules/predictions/ResultsTable.tsx`
- Both `calculateMatchPoints` and `penaltyCorrect` compare `prediction.penalties` directly to `prediction.match.penalties`.
- When stored value is `null` and actual result is `false`, the UI shows `+1` and inflates displayed points.

### 3) Backend scoring query penalizes `NULL` penalty predictions

- File: `points-are-bad/internal/db/points.go`
- In `UpdatePoints`, scoring adds `+1` when:
  - `can_have_penalties` and match `penalties IS NOT NULL`, and
  - `(pred_penalties IS NULL OR pred_penalties != penalties)`
- So `NULL` is always treated as wrong, even when user intent was "no penalties".

## Fix outline

1. **Normalize penalty prediction to boolean in frontend payloads**
   - In `PredictionsTable.tsx`, send `false` (not `null`) for eligible matches when checkbox is unchecked.
   - Keep `null` only for matches where `can_have_penalties` is `false`.

2. **Normalize before frontend comparison/display**
   - In `ResultsTable.tsx`, compare with `const predictedPens = prediction.penalties ?? false` for penalty-enabled matches.
   - Use the normalized value in both the penalty badge (`+0`/`+1`) and `calculateMatchPoints`.

3. **Update backend SQL scoring to match product behavior**
   - In `points.go`, replace `(pred_penalties IS NULL OR pred_penalties != penalties)` with `COALESCE(pred_penalties, FALSE) != penalties`.
   - This aligns backend scoring with the UI rule: unchecked means "predict no penalties".

4. **Backfill existing data (one-off migration/query)**
   - Set `predictions.penalties = FALSE` where:
     - match `can_have_penalties = TRUE`,
     - prediction has score values (submitted),
     - and `predictions.penalties IS NULL`.
   - Re-run points recalculation after backfill.

5. **Admin match result input: split into explicit Yes/No choices**
   - File: `frontend/src/modules/admin/MatchAdmin.tsx`.
   - In the edit modal, replace the single `Penalties occurred` checkbox with two controlled checkboxes:
     - `Yes` -> `selectedMatchForm.penalties = true`
     - `No` -> `selectedMatchForm.penalties = false`
   - Keep the checkboxes mutually exclusive (checking one unchecks the other).
   - Keep `null` only as an intentional "unknown/not set yet" state; when saving completed matches, send explicit `true`/`false`.
   - Update styles in `frontend/src/styles/admin/MatchAdmin.module.css` to render the two boxes as one small inline group.

## Verification checklist

- Submit a prediction for a penalties-enabled match with checkbox unchecked and confirm API stores `false`.
- For an actual `penalties = false` result, verify both frontend row display and backend total points do **not** add `+1`.
- For an actual `penalties = true` result, verify unchecked prediction adds `+1` and checked prediction adds `+0`.
