package db

import (
	"github.com/google/uuid"
	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func (d *Driver) PopulatePredictionsByUserId(userId string) error {
	var matchIds []s.MatchIdOnly
	if err := d.db.Model(matchPlaceHolder).Find(&matchIds).Error; err != nil {
		return err
	}

	n := len(matchIds)
	if n == 0 {
		return nil
	}

	predArr := make([]s.Prediction, n)
	for i := 0; i < n; i++ {
		predArr[i] = s.Prediction{
			PredictionId: uuid.NewString(),
			MatchId:      matchIds[i].Id,
			UserId:       userId,
		}
	}

	return d.db.Create(&predArr).Error
}

func (d *Driver) PopulatePredictionsByMatchId(matchId string) error {
	var userIds []s.UserId
	if err := d.db.Model(userPlaceholder).Find(&userIds).Error; err != nil {
		return err
	}

	n := len(userIds)
	if n == 0 {
		return nil
	}

	predArr := make([]s.Prediction, n)
	for i := 0; i < n; i++ {
		predArr[i] = s.Prediction{
			PredictionId: uuid.NewString(),
			MatchId:      matchId,
			UserId:       userIds[i].Id,
		}
	}

	return d.db.Create(&predArr).Error
}
