package db

import (
	"context"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/google/uuid"
)

// PopulatePredictionsByUserId creates empty predictions for every match for the given user.
func (d *Driver) PopulatePredictionsByUserID(ctx context.Context, userID string) error {
	var matchIDs []s.MatchIdOnly
	if err := d.db.WithContext(ctx).Model(matchModel).Find(&matchIDs).Error; err != nil {
		return err
	}

	if len(matchIDs) == 0 {
		return nil
	}

	preds := make([]s.Prediction, len(matchIDs))
	for i, m := range matchIDs {
		preds[i] = s.Prediction{
			PredictionId: uuid.NewString(),
			MatchId:      m.Id,
			UserId:       userID,
		}
	}

	return d.db.WithContext(ctx).Create(&preds).Error
}

// PopulatePredictionsByMatchId creates empty predictions for every user for the given match.
func (d *Driver) PopulatePredictionsByMatchID(ctx context.Context, matchID string) error {
	var userIDs []s.UserId
	if err := d.db.WithContext(ctx).Model(userModel).Find(&userIDs).Error; err != nil {
		return err
	}

	if len(userIDs) == 0 {
		return nil
	}

	preds := make([]s.Prediction, len(userIDs))
	for i, u := range userIDs {
		preds[i] = s.Prediction{
			PredictionId: uuid.NewString(),
			MatchId:      matchID,
			UserId:       u.Id,
		}
	}

	return d.db.WithContext(ctx).Create(&preds).Error
}
