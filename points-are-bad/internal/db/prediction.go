package db

import (
	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"gorm.io/gorm"
)

var predictionPlaceholder s.Prediction

// GetUserPredictionsById returns all predictions for a user, joined with match data.
func (d *Driver) GetUserPredictionsById(userID string) ([]s.UserPredictionWithMatch, error) {
	var preds []s.UserPredictionWithMatch
	result := d.db.Joins("Match").Where("user_id = ?", userID).Order("match_date ASC").Find(&preds)
	return preds, result.Error
}

// UpdateUserPredictions saves prediction goal values for a user.
func (d *Driver) UpdateUserPredictions(userID string, preds []s.UserPrediction) error {
	goals := map[string]interface{}{
		"home_goals": nil,
		"away_goals": nil,
	}

	var result *gorm.DB
	for _, p := range preds {
		goals["home_goals"] = p.HomeGoals
		goals["away_goals"] = p.AwayGoals

		result = d.db.Model(predictionPlaceholder).Where(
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
