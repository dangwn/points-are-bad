# Penalty Prediction Feature - Implementation Plan

## Overview

Add penalty prediction functionality: admins mark matches as eligible for penalties at creation time, users predict whether penalties will occur, and incorrect penalty predictions add +1 point. A prediction is only counted as "correct" (0 points) if the penalty prediction is also correct.

---

## 1. Database Schema Changes

### File: `pab-local/tables_create.sql`

Add two columns to the `matches` table:

```sql
can_have_penalties BOOLEAN NOT NULL DEFAULT FALSE,
penalties BOOLEAN DEFAULT NULL
```

- `can_have_penalties`: set by admin at match creation; determines whether users see a penalty checkbox
- `penalties`: the actual result (did penalties happen?), set by admin after the match concludes; NULL until result is entered

Add one column to the `predictions` table:

```sql
penalties BOOLEAN DEFAULT NULL
```

- `penalties`: the user's prediction of whether penalties will occur; NULL means no prediction made

### Migration SQL (for existing environments)

```sql
ALTER TABLE matches ADD COLUMN can_have_penalties BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE matches ADD COLUMN penalties BOOLEAN DEFAULT NULL;
ALTER TABLE predictions ADD COLUMN penalties BOOLEAN DEFAULT NULL;
```

---

## 2. Go Schema Changes

### File: `points-are-bad/internal/db/schema/match.go`

Update the `Match` struct:

```go
type Match struct {
    Id               string    `json:"match_id" gorm:"primarykey;column:match_id"`
    MatchDateTimeUTC time.Time `json:"match_datetime_utc" gorm:"column:match_datetime_utc"`
    Home             string    `json:"home"`
    Away             string    `json:"away"`
    HomeGoals        *int      `json:"home_goals"`
    AwayGoals        *int      `json:"away_goals"`
    MatchDay         *int      `json:"match_day" gorm:"column:match_day;not null;default:-1"`
    CanHavePenalties bool      `json:"can_have_penalties" gorm:"column:can_have_penalties;not null;default:false"`
    Penalties        *bool     `json:"penalties" gorm:"column:penalties"`
}
```

Update the `MatchInfo` struct (non-admin view, no goals):

```go
type MatchInfo struct {
    MatchDateTimeUTC time.Time `json:"match_datetime_utc" gorm:"column:match_datetime_utc"`
    Home             string    `json:"home"`
    Away             string    `json:"away"`
    MatchDay         *int      `json:"match_day" gorm:"column:match_day;not null;default:-1"`
    CanHavePenalties bool      `json:"can_have_penalties" gorm:"column:can_have_penalties;not null;default:false"`
}
```

Update the `MatchWithoutGoals` struct:

```go
type MatchWithoutGoals struct {
    Id               string    `json:"match_id"`
    MatchDateTimeUTC time.Time `json:"match_datetime_utc" gorm:"column:match_datetime_utc"`
    Home             string    `json:"home"`
    Away             string    `json:"away"`
    MatchDay         *int      `json:"match_day" gorm:"column:match_day;not null;default:-1"`
    CanHavePenalties bool      `json:"can_have_penalties" gorm:"column:can_have_penalties;not null;default:false"`
}
```

### File: `points-are-bad/internal/db/schema/prediction.go`

Update the `Prediction` struct:

```go
type Prediction struct {
    PredictionId string `gorm:"primarykey;column:prediction_id"`
    HomeGoals    *int   `gorm:"column:home_goals"`
    AwayGoals    *int   `gorm:"column:away_goals"`
    Penalties    *bool  `gorm:"column:penalties"`
    MatchId      string `gorm:"foreignKey;column:match_id"`
    UserId       string `gorm:"foreignKey;column:user_id"`
}
```

Update the `UserPrediction` struct (update payload):

```go
type UserPrediction struct {
    PredictionId string `json:"prediction_id"`
    HomeGoals    *int   `json:"home_goals"`
    AwayGoals    *int   `json:"away_goals"`
    Penalties    *bool  `json:"penalties"`
}
```

Update the `UserPredictionWithMatch` struct:

```go
type UserPredictionWithMatch struct {
    PredictionId string `json:"prediction_id"`
    HomeGoals    *int   `json:"home_goals"`
    AwayGoals    *int   `json:"away_goals"`
    Penalties    *bool  `json:"penalties"`
    MatchId      string `json:"-"`
    Match        Match  `json:"match" gorm:"foreignKey:MatchId;references:Id"`
}
```

---

## 3. Go DB Layer Changes

### File: `points-are-bad/internal/db/match.go`

Update `CreateMatch` to include `CanHavePenalties`:

```go
func (d *Driver) CreateMatch(ctx context.Context, m s.MatchInfo) (*s.Match, error) {
    match := &s.Match{
        Id:               uuid.NewString(),
        MatchDateTimeUTC: m.MatchDateTimeUTC.UTC(),
        Home:             m.Home,
        Away:             m.Away,
        MatchDay:         m.MatchDay,
        CanHavePenalties: m.CanHavePenalties,
    }
    // ... rest unchanged
}
```

No changes needed to `UpdateMatch` - GORM's `Save` already persists all fields including `Penalties`.

### File: `points-are-bad/internal/db/prediction.go`

Update `UpdateUserPredictions` to include `Penalties`:

```go
func (d *Driver) UpdateUserPredictions(ctx context.Context, userID string, preds []s.UserPrediction) error {
    fields := map[string]interface{}{
        "home_goals": nil,
        "away_goals": nil,
        "penalties":  nil,
    }

    var result *gorm.DB
    for _, p := range preds {
        fields["home_goals"] = p.HomeGoals
        fields["away_goals"] = p.AwayGoals
        fields["penalties"] = p.Penalties

        result = d.db.WithContext(ctx).Model(predictionModel).Where(
            "user_id = ?", userID,
        ).Where(
            "prediction_id = ?", p.PredictionId,
        ).Updates(fields)

        if result.Error != nil {
            return result.Error
        }
    }

    return nil
}
```

### File: `points-are-bad/internal/db/points.go`

Update the `UpdatePoints` SQL query to factor in penalty scoring:

```go
func (d *Driver) UpdatePoints(ctx context.Context, nullPredictionsPenalty int) error {
    nowUTC := time.Now().UTC()
    todayStartUTC := time.Date(nowUTC.Year(), nowUTC.Month(), nowUTC.Day(), 0, 0, 0, 0, time.UTC)
    nextDayStartUTC := todayStartUTC.AddDate(0, 0, 1)

    query := `UPDATE users
        SET points = new_points.points, correct_scores = new_points.correct_scores, largest_error = new_points.largest_error, position = new_points.position
        FROM (
                SELECT *, RANK() OVER (ORDER BY points ASC, correct_scores DESC, largest_error ASC) as position
                FROM (
                    SELECT user_id, SUM(points) as points, COUNT(CASE WHEN points = 0 THEN 1 END) as correct_scores, MAX(points) as largest_error
                    FROM (
                        SELECT user_id,
                            CASE
                                WHEN pred_hg IS NULL OR pred_ag IS NULL THEN ?
                                WHEN can_have_penalties AND penalties IS NOT NULL AND (pred_penalties IS NULL OR pred_penalties != penalties)
                                    THEN ABS(pred_hg - hg) + ABS(pred_ag - ag) + 1
                                ELSE ABS(pred_hg - hg) + ABS(pred_ag - ag)
                            END as points
                        FROM (
                            SELECT user_id, pred_hg, pred_ag, pred_penalties, home_goals as hg, away_goals as ag, can_have_penalties, penalties
                            FROM (
                                SELECT user_id, home_goals as pred_hg, away_goals as pred_ag, penalties as pred_penalties, match_id
                                FROM predictions
                            ) as t1
                            JOIN matches on t1.match_id = matches.match_id
                            WHERE
                            matches.match_datetime_utc < ? AND
                            matches.home_goals IS NOT NULL AND
                            matches.away_goals IS NOT NULL
                        ) as t2
                    ) as t3
                    GROUP BY user_id
                ) as t4
        ) as new_points
        WHERE users.user_id = new_points.user_id`

    return d.db.WithContext(ctx).Exec(query, nullPredictionsPenalty, nextDayStartUTC).Error
}
```

Key scoring logic:
- If `can_have_penalties = true` AND `penalties IS NOT NULL` (result entered) AND the user's penalty prediction is wrong (NULL or mismatched): add +1 point
- A "correct score" (0 points) naturally requires the penalty prediction to be correct, because wrong penalty adds 1

---

## 4. Go Handler Changes

### File: `points-are-bad/gateway/matchhandlers.go`

**`createMatchHandler`** - The `MatchInfo` struct already includes `CanHavePenalties` via the schema change, so binding JSON will pick it up. No handler logic change needed beyond what the schema provides.

**`updateMatchHandler`** - The `Match` struct already includes `Penalties` via the schema change. The existing handler binds the full `Match` payload and saves it. The admin can now set the `penalties` result when editing a match. The `can_have_penalties` field will be included in the update payload from the frontend, but since we don't show it in the edit UI, it will just carry through from the existing value.

### File: `points-are-bad/gateway/predictionhandlers.go`

No handler-level changes needed. The `UpdateUserPredictions` DB call already accepts `[]schema.UserPrediction` which now includes the `Penalties` field.

---

## 5. Swagger Documentation

After all Go changes, regenerate swagger docs:

```bash
cd points-are-bad && swag init
```

---

## 6. Frontend Type Changes

### File: `frontend/src/types/match.ts`

```typescript
export type MatchWithoutGoals = {
  match_datetime_utc: string;
  match_day: number;
  home: string;
  away: string;
  can_have_penalties: boolean;
};

export type Match = MatchWithoutGoals & {
  home_goals: number | null;
  away_goals: number | null;
  penalties: boolean | null;
};

export type MatchWithId = Match & {
  match_id: string;
};
```

Note: `MatchDaySelection`, `AllMatchDays`, and `MatchDayMatches` remain unchanged.

### File: `frontend/src/types/predictions.ts`

```typescript
export type UserPrediction = {
  prediction_id: string;
  home_goals: number | null;
  away_goals: number | null;
  penalties: boolean | null;
  match: {
    match_datetime_utc: string;
    match_day: number;
    home: string;
    away: string;
    home_goals: number | null;
    away_goals: number | null;
    can_have_penalties: boolean;
    penalties: boolean | null;
  };
  user: {
    username: string;
    is_admin: boolean;
  };
};

export type NewPrediction = {
  prediction_id: string;
  home_goals: number | null;
  away_goals: number | null;
  penalties: boolean | null;
};
```

---

## 7. Frontend - Predictions Table (User View)

### File: `frontend/src/modules/predictions/PredictionsTable.tsx`

Add a "Penalties?" column to the predictions table:
- **Header:** Add a `<th>` column header "Pens?" between "Away Goals" and "Away" (or at the end)
- **Body rows:**
  - If `prediction.match.can_have_penalties === false`: render a dash (`-`)
  - If in edit mode and `can_have_penalties === true`: render a checkbox input, checked state driven by `prediction.penalties`
  - If NOT in edit mode and `can_have_penalties === true`: render the current value as a checkbox (disabled) or text ("Yes"/"No"/"-")

Update `handlePredictionsChange` to also handle penalty changes, or add a new `handlePenaltiesChange` function:

```typescript
const handlePenaltiesChange = (predictionId: string, penalties: boolean | null) => {
  const newPredictions: UserPrediction[] = [...predictionsData];
  const predictionIndex: number = newPredictions.findIndex(
    (pred) => pred.prediction_id === predictionId
  );
  newPredictions[predictionIndex].penalties = penalties;
  setPredictionsData(newPredictions);
};
```

Update `submitEditedPredictions` to include `penalties` in the `NewPrediction` mapping:

```typescript
const newUserPredictions: NewPrediction[] = predictionsData
  .map((pred) => ({
    prediction_id: pred.prediction_id,
    home_goals: pred.home_goals,
    away_goals: pred.away_goals,
    penalties: pred.penalties,
  }))
  .filter(
    (pred) =>
      pred.home_goals !== null &&
      !isNaN(pred.home_goals) &&
      pred.away_goals !== null &&
      !isNaN(pred.away_goals)
  );
```

---

## 8. Frontend - Results Table (User View)

### File: `frontend/src/modules/predictions/ResultsTable.tsx`

Update the `calculateMatchPoints` function:

```typescript
const calculateMatchPoints = (pred: UserPrediction): number => {
  if (pred.match.home_goals === null || pred.match.away_goals === null) {
    return 0;
  } else if (pred.home_goals === null || pred.away_goals === null) {
    return NULL_PREDICTION_PENALTY;
  }

  let points =
    Math.abs(pred.home_goals - pred.match.home_goals) +
    Math.abs(pred.away_goals - pred.match.away_goals);

  if (
    pred.match.can_have_penalties &&
    pred.match.penalties !== null &&
    pred.penalties !== pred.match.penalties
  ) {
    points += 1;
  }

  return points;
};
```

Add penalty result indicator to the results display. For each match row, when `can_have_penalties === true`:
- Show a small indicator (e.g., an icon or text) showing whether the penalty prediction was correct
- Example: checkmark or "Pens: Correct" / "Pens: +1"
- When `can_have_penalties === false`: show nothing or a dash

Suggested UI approach - add a row or inline indicator after the points cell:

```tsx
{pred.match.can_have_penalties && pred.match.penalties !== null && (
  <span className={pred.penalties === pred.match.penalties ? styles.penaltyCorrect : styles.penaltyWrong}>
    {pred.penalties === pred.match.penalties ? 'Pens +0' : 'Pens +1'}
  </span>
)}
```

### File: `frontend/src/styles/PredictionsPage.module.css`

Add styles for penalty indicators:

```css
.penaltyCorrect {
  color: var(--muted-text-color);
  font-size: 0.75em;
}

.penaltyWrong {
  color: #ab0000;
  font-size: 0.75em;
}

.penaltyCheckbox {
  width: 18px;
  height: 18px;
  cursor: pointer;
  accent-color: var(--primary-color);
}
```

---

## 9. Frontend - Admin Match Creation

### File: `frontend/src/modules/admin/MatchAdmin.tsx`

**Update `NewMatchForm` type:**

```typescript
type NewMatchForm = {
  home: string;
  away: string;
  match_datetime_local: string;
  match_day: number | '';
  can_have_penalties: boolean;
};
```

**Update initial state:**

```typescript
const [newMatchForm, setNewMatchForm] = useState<NewMatchForm>({
  home: '',
  away: '',
  match_datetime_local: '',
  match_day: '',
  can_have_penalties: false,
});
```

**Update `closeCreateModal`** to reset `can_have_penalties`:

```typescript
setNewMatchForm({
  home: '',
  away: '',
  match_datetime_local: '',
  match_day: '',
  can_have_penalties: false,
});
```

**Update `handleCreateMatch`** to include `can_have_penalties` in the payload:

```typescript
await createMatch({
  home: newMatchForm.home.trim(),
  away: newMatchForm.away.trim(),
  match_datetime_utc: toUTCDateTimeFromLocalInput(newMatchForm.match_datetime_local),
  match_day: newMatchForm.match_day,
  can_have_penalties: newMatchForm.can_have_penalties,
});
```

**Update Create modal JSX** - add a checkbox in the `formGrid`:

```tsx
<label className={styles.checkboxLabel}>
  <input
    type="checkbox"
    checked={newMatchForm.can_have_penalties}
    onChange={(e) =>
      setNewMatchForm((prev) => ({ ...prev, can_have_penalties: e.target.checked }))
    }
  />
  Can have penalties
</label>
```

**Update `MatchEditForm` type** - add `penalties` for the actual result:

```typescript
type MatchEditForm = {
  match_id: string;
  home: string;
  away: string;
  match_datetime_local: string;
  match_day: number;
  home_goals: string;
  away_goals: string;
  can_have_penalties: boolean;
  penalties: boolean | null;
};
```

**Update `buildEditForm`:**

```typescript
const buildEditForm = (match: MatchWithId): MatchEditForm => {
  return {
    match_id: match.match_id,
    home: match.home,
    away: match.away,
    match_datetime_local: toLocalDateTimeInputFromUTC(match.match_datetime_utc),
    match_day: match.match_day,
    home_goals:
      match.home_goals === null || Number.isNaN(match.home_goals) ? '' : String(match.home_goals),
    away_goals:
      match.away_goals === null || Number.isNaN(match.away_goals) ? '' : String(match.away_goals),
    can_have_penalties: match.can_have_penalties,
    penalties: match.penalties,
  };
};
```

**Update Edit modal JSX** - add penalties result field (only when `can_have_penalties` is true):

```tsx
{selectedMatchForm.can_have_penalties && (
  <label className={styles.checkboxLabel}>
    <input
      type="checkbox"
      checked={selectedMatchForm.penalties ?? false}
      onChange={(e) =>
        setSelectedMatchForm((prev) =>
          prev ? { ...prev, penalties: e.target.checked } : null
        )
      }
    />
    Penalties occurred
  </label>
)}
```

**Update `handleUpdateMatch`** to include `penalties` and `can_have_penalties` in the payload:

```typescript
const payload: MatchWithId = {
  match_id: selectedMatchForm.match_id,
  home: selectedMatchForm.home.trim(),
  away: selectedMatchForm.away.trim(),
  match_datetime_utc: toUTCDateTimeFromLocalInput(selectedMatchForm.match_datetime_local),
  match_day: selectedMatchForm.match_day,
  home_goals: parseGoalsInput(selectedMatchForm.home_goals),
  away_goals: parseGoalsInput(selectedMatchForm.away_goals),
  can_have_penalties: selectedMatchForm.can_have_penalties,
  penalties: selectedMatchForm.can_have_penalties ? selectedMatchForm.penalties : null,
};
```

### File: `frontend/src/styles/admin/MatchAdmin.module.css`

Add checkbox label style:

```css
.checkboxLabel {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.95rem;
  color: var(--text-color);
  cursor: pointer;
}
```

---

## 10. Frontend - Rules Page

### File: `frontend/src/modules/rules/RulesPage.tsx`

Add a new section after "How Points Work" explaining penalty predictions:

```tsx
<h2 className={styles.heading}>Penalty Predictions</h2>
<p className={styles.bodyText}>
  Some matches (e.g. knockout rounds) may go to penalties. When a match is marked
  as eligible for penalties, you will see a checkbox in your predictions.
</p>
<ul className={styles.list}>
  <li>Tick the box if you think the match will go to penalties.</li>
  <li>
    If your penalty prediction is wrong, you receive <strong>+1 point</strong> on
    top of your score prediction points.
  </li>
  <li>
    A prediction is only counted as a <strong>correct score</strong> (0 points) if
    you also get the penalty prediction right.
  </li>
</ul>

<h3 className={styles.subHeading}>Example</h3>
<p className={styles.bodyText}>
  You predict <strong>1-1</strong> with penalties. The match ends{' '}
  <strong>1-1</strong> but without penalties.
</p>
<ul className={styles.list}>
  <li>Score gap: 0 points</li>
  <li>Penalty prediction wrong: +1 point</li>
  <li>
    Total: <strong>1 point</strong> (not a correct score)
  </li>
</ul>
```

---

## 11. Frontend API Request Changes

### File: `frontend/src/lib/adminRequests.ts`

The `createMatch` function sends `MatchWithoutGoals` which now includes `can_have_penalties`. No function signature change needed; the type update propagates automatically.

The `updateMatch` function sends `MatchWithId` which now includes `penalties` and `can_have_penalties`. No function signature change needed.

### File: `frontend/src/lib/requests.ts`

The `updateUserPredictions` function sends `NewPrediction[]` which now includes `penalties`. No function signature change needed.

---

## 12. Integration Test Updates

### File: `scripts/integration_test.py`

Add test cases for penalty prediction flow:

1. **Create match with `can_have_penalties=true`** - verify response includes the field
2. **Submit prediction with penalties** - PUT prediction including `penalties: true`
3. **Update match with penalties result** - PUT match with `penalties: true`
4. **Calculate points** - verify penalty scoring logic (correct prediction = no extra point, wrong = +1)
5. **Verify correct_scores** - an exact score prediction with wrong penalty prediction should NOT count as correct

---

## 13. Unit Test Updates

### File: `points-are-bad/gateway/matchhandlers_test.go` (or new test file)

Add test cases:
- `TestCreateMatchHandler_WithPenalties` - verify `can_have_penalties` is accepted in create payload
- `TestUpdateMatchHandler_WithPenaltiesResult` - verify `penalties` result can be set

### File: `points-are-bad/gateway/predictionhandlers_test.go` (new file or extend existing)

Add test cases:
- `TestUpdatePredictions_WithPenalties` - verify penalty prediction is accepted in update payload

---

## 14. Summary of Changes by File

| File | Change |
|------|--------|
| `pab-local/tables_create.sql` | Add `can_have_penalties` and `penalties` to matches; add `penalties` to predictions |
| `points-are-bad/internal/db/schema/match.go` | Add `CanHavePenalties` and `Penalties` fields to `Match`, `MatchInfo`, `MatchWithoutGoals` |
| `points-are-bad/internal/db/schema/prediction.go` | Add `Penalties` field to `Prediction`, `UserPrediction`, `UserPredictionWithMatch` |
| `points-are-bad/internal/db/match.go` | Update `CreateMatch` to set `CanHavePenalties` |
| `points-are-bad/internal/db/prediction.go` | Update `UpdateUserPredictions` to persist `Penalties` |
| `points-are-bad/internal/db/points.go` | Update `UpdatePoints` SQL to include penalty scoring |
| `points-are-bad/gateway/matchhandlers.go` | No logic changes needed (schema handles it) |
| `points-are-bad/gateway/predictionhandlers.go` | No logic changes needed (schema handles it) |
| `points-are-bad/docs/` | Regenerate swagger |
| `frontend/src/types/match.ts` | Add `can_have_penalties` to `MatchWithoutGoals`; add `penalties` to `Match` |
| `frontend/src/types/predictions.ts` | Add `penalties` to `UserPrediction`, `NewPrediction`, and nested match |
| `frontend/src/modules/predictions/PredictionsTable.tsx` | Add penalty checkbox column |
| `frontend/src/modules/predictions/ResultsTable.tsx` | Add penalty result indicator, update `calculateMatchPoints` |
| `frontend/src/modules/admin/MatchAdmin.tsx` | Add checkbox to create modal; add penalties result to edit modal |
| `frontend/src/modules/rules/RulesPage.tsx` | Add penalty rules section |
| `frontend/src/styles/PredictionsPage.module.css` | Add penalty-related styles |
| `frontend/src/styles/admin/MatchAdmin.module.css` | Add checkbox label style |
| `scripts/integration_test.py` | Add penalty flow tests |

---

## 15. Implementation Order

1. Database schema (SQL file update)
2. Go schema structs
3. Go DB layer (match.go, prediction.go, points.go)
4. Regenerate swagger
5. Go unit tests
6. Frontend types
7. Frontend admin (MatchAdmin create/edit)
8. Frontend predictions (PredictionsTable, ResultsTable)
9. Frontend rules page
10. Frontend styles
11. Integration tests
12. Run pre-commit and fix any issues
