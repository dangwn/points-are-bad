-- Backfill: set predictions.penalties = FALSE where:
--   - the match has can_have_penalties = TRUE
--   - the prediction has been submitted (home_goals and away_goals are not null)
--   - predictions.penalties IS NULL
--
-- After running this, trigger a points recalculation via POST /points/calculate.

UPDATE predictions
SET penalties = FALSE
FROM matches
WHERE predictions.match_id = matches.match_id
  AND matches.can_have_penalties = TRUE
  AND predictions.home_goals IS NOT NULL
  AND predictions.away_goals IS NOT NULL
  AND predictions.penalties IS NULL;
