package db

import (
	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"gorm.io/gorm"
)

var predictionPlaceholder s.Prediction

func (d *Driver) GetUserPredictionsById(userId string) ([]s.UserPredictionWithMatch, error) {
	var preds []s.UserPredictionWithMatch
	result := d.db.Joins("Match").Where("user_id = ?", userId).Order("match_date ASC").Find(&preds)
	return preds, result.Error
}

func (d *Driver) UpdateUserPredictions(userId string, preds []s.UserPrediction) error {
	var result *gorm.DB
	goals := map[string]interface{}{
		"home_goals": nil,
		"away_goals": nil,
	}

	for _, p := range preds {
		goals["home_goals"] = p.HomeGoals
		goals["away_goals"] = p.AwayGoals

		result = d.db.Model(predictionPlaceholder).Where(
			"user_id = ?", userId,
		).Where(
			"prediction_id = ?", p.PredictionId,
		).Updates(goals)

		if result.Error != nil {
			return result.Error
		}
	}

	return nil
}
