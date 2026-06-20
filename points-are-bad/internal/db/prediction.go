package db

import (
	"context"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

var predictionModel s.Prediction

// GetUserPredictionsByID returns all predictions for a user, joined with match data.
func (d *Driver) GetUserPredictionsByID(ctx context.Context, userID string) ([]s.UserPredictionWithMatch, error) {
	var preds []s.UserPredictionWithMatch
	result := d.db.WithContext(ctx).Joins("Match").Where("user_id = ?", userID).Order("match_datetime_utc ASC").Find(&preds)
	return preds, result.Error
}

// GetUserPredictionsByIDAndMatchDay returns user predictions for a specific match day.
func (d *Driver) GetUserPredictionsByIDAndMatchDay(ctx context.Context, userID string, matchDay int) ([]s.UserPredictionWithMatch, error) {
	var preds []s.UserPredictionWithMatch
	result := d.db.WithContext(ctx).
		Joins("Match").
		Where("user_id = ?", userID).
		Where("match_day = ?", matchDay).
		Order("match_datetime_utc ASC").
		Find(&preds)
	return preds, result.Error
}

// UpdateUserPredictions saves prediction goal values for a user.
func (d *Driver) UpdateUserPredictions(ctx context.Context, userID string, preds []s.UserPrediction) error {
	for _, p := range preds {
		result := d.db.WithContext(ctx).
			Model(predictionModel).
			Select("home_goals", "away_goals", "penalties").
			Where("user_id = ?", userID).
			Where("prediction_id = ?", p.PredictionId).
			Updates(map[string]interface{}{
				"home_goals": p.HomeGoals,
				"away_goals": p.AwayGoals,
				"penalties":  p.Penalties,
			})

		if result.Error != nil {
			return result.Error
		}
	}

	return nil
}

// GetMatchPredictionsByMatchID returns all prediction rows for a specific match.
func (d *Driver) GetMatchPredictionsByMatchID(ctx context.Context, matchID string) ([]s.MatchPredictionRow, error) {
	var preds []s.MatchPredictionRow
	result := d.db.WithContext(ctx).
		Model(predictionModel).
		Where("match_id = ?", matchID).
		Order("prediction_id ASC").
		Find(&preds)
	return preds, result.Error
}
