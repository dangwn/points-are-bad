package schema

// Prediction is the stored prediction row for a user and match.
type Prediction struct {
	PredictionId string `gorm:"primarykey;column:prediction_id"`
	HomeGoals    *int   `gorm:"column:home_goals"`
	AwayGoals    *int   `gorm:"column:away_goals"`
	Penalties    *bool  `gorm:"column:penalties"`
	MatchId      string `gorm:"foreignKey;column:match_id"`
	UserId       string `gorm:"foreignKey;column:user_id"`
}

// UserPrediction is the update payload for a user's prediction.
type UserPrediction struct {
	PredictionId string `json:"prediction_id"`
	HomeGoals    *int   `json:"home_goals"`
	AwayGoals    *int   `json:"away_goals"`
	Penalties    *bool  `json:"penalties"`
}

// UserPredictionWithMatch joins prediction data with match details.
type UserPredictionWithMatch struct {
	PredictionId string `json:"prediction_id"`
	HomeGoals    *int   `json:"home_goals"`
	AwayGoals    *int   `json:"away_goals"`
	Penalties    *bool  `json:"penalties"`
	MatchId      string `json:"-"`
	Match        Match  `json:"match" gorm:"foreignKey:MatchId;references:Id"`
}

// UserPredictionsByMatchDay partitions a user's predictions for one match day.
type UserPredictionsByMatchDay struct {
	CompletedPredictions []UserPredictionWithMatch `json:"completed_predictions"`
	UpcomingPredictions  []UserPredictionWithMatch `json:"upcoming_predictions"`
}

// TableName overrides the GORM table name.
func (UserPredictionWithMatch) TableName() string {
	return "predictions"
}
