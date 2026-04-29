package schema

type Prediction struct {
	PredictionId string `gorm:"primarykey;column:prediction_id"`
	HomeGoals    *int   `gorm:"column:home_goals"`
	AwayGoals    *int   `gorm:"column:away_goals"`
	MatchId      string `gorm:"foreignKey;column:match_id"`
	UserId       string `gorm:"foreignKey;column:user_id"`
}

// Formely Prediction
type UserPrediction struct {
	PredictionId string `json:"prediction_id"`
	HomeGoals    *int   `json:"home_goals"`
	AwayGoals    *int   `json:"away_goals"`
}

// Formerly PredictionWithMatch
type UserPredictionWithMatch struct {
	PredictionId string `json:"prediction_id"`
	HomeGoals    *int   `json:"home_goals"`
	AwayGoals    *int   `json:"away_goals"`
	MatchId      string `json:"-"`
	Match        Match  `json:"match" gorm:"foreignKey:MatchId;references:Id"`
}

func (U UserPredictionWithMatch) TableName() string {
	return "predictions"
}
