package db

import (
	"context"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"gorm.io/gorm"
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
	goals := map[string]interface{}{
		"home_goals": nil,
		"away_goals": nil,
	}

	var result *gorm.DB
	for _, p := range preds {
		goals["home_goals"] = p.HomeGoals
		goals["away_goals"] = p.AwayGoals

		result = d.db.WithContext(ctx).Model(predictionModel).Where(
			"user_id = ?", userID,
		).Where(
			"prediction_id = ?", p.PredictionId,
		).Updates(goals)

		if result.Error != nil {
			return result.Error
		}
	}

	return nil
}
