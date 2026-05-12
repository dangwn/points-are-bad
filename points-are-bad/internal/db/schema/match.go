package schema

import (
	"encoding/json"
	"time"
)

type MatchDaySelection struct {
	CurrentMatchDay  *int `json:"current_match_day"`
	NextMatchDay     *int `json:"next_match_day"`
	SelectedMatchDay *int `json:"selected_match_day"`
}

type MatchIdOnly struct {
	Id string `json:"match_id" query:"match_id" form:"match_id" gorm:"primarykey;column:match_id"`
}

type MatchInfo struct {
	MatchDateTimeUTC time.Time `json:"match_datetime_utc" gorm:"column:match_datetime_utc"`
	Home             string    `json:"home"`
	Away             string    `json:"away"`
	MatchDay         *int      `json:"match_day" gorm:"column:match_day;not null;default:-1"`
}

// MarshalBinary implements encoding.BinaryMarshaler for Redis caching.
func (m MatchInfo) MarshalBinary() ([]byte, error) {
	return json.Marshal(m)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for Redis caching.
func (m *MatchInfo) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, m)
}

type MatchWithoutGoals struct {
	Id               string    `json:"match_id"`
	MatchDateTimeUTC time.Time `json:"match_datetime_utc" gorm:"column:match_datetime_utc"`
	Home             string    `json:"home"`
	Away             string    `json:"away"`
	MatchDay         *int      `json:"match_day" gorm:"column:match_day;not null;default:-1"`
}

type Match struct {
	Id               string    `json:"match_id" gorm:"primarykey;column:match_id"`
	MatchDateTimeUTC time.Time `json:"match_datetime_utc" gorm:"column:match_datetime_utc"`
	Home             string    `json:"home"`
	Away             string    `json:"away"`
	HomeGoals        *int      `json:"home_goals"`
	AwayGoals        *int      `json:"away_goals"`
	MatchDay         *int      `json:"match_day" gorm:"column:match_day;not null;default:-1"`
}
