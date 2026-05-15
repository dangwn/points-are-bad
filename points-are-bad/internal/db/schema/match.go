package schema

import (
	"encoding/json"
	"time"
)

// MatchDaySelection describes current, next, and active match day values.
type MatchDaySelection struct {
	CurrentMatchDay  *int `json:"current_match_day"`
	NextMatchDay     *int `json:"next_match_day"`
	SelectedMatchDay *int `json:"selected_match_day"`
}

// AllMatchDays groups complete and upcoming match day numbers.
type AllMatchDays struct {
	CompleteMatchDays []int `json:"complete_matchdays"`
	UpcomingMatchDays []int `json:"upcoming_matchdays"`
}

// MatchDayMatches partitions match-day fixtures by kickoff status.
type MatchDayMatches struct {
	CompletedMatches []MatchInfo `json:"completed_matches"`
	UpcomingMatches  []MatchInfo `json:"upcoming_matches"`
}

// MatchIdOnly is a projection containing only a match ID.
type MatchIdOnly struct {
	Id string `json:"match_id" query:"match_id" form:"match_id" gorm:"primarykey;column:match_id"`
}

// MatchInfo is a match view without score fields.
type MatchInfo struct {
	MatchDateTimeUTC time.Time `json:"match_datetime_utc" gorm:"column:match_datetime_utc"`
	Home             string    `json:"home"`
	Away             string    `json:"away"`
	MatchDay         *int      `json:"match_day" gorm:"column:match_day;not null;default:-1"`
	CanHavePenalties bool      `json:"can_have_penalties" gorm:"column:can_have_penalties;not null;default:false"`
}

// MarshalBinary implements encoding.BinaryMarshaler for Redis caching.
func (m MatchInfo) MarshalBinary() ([]byte, error) {
	return json.Marshal(m)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for Redis caching.
func (m *MatchInfo) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, m)
}

// MatchWithoutGoals is the API response shape for non-admin match views.
type MatchWithoutGoals struct {
	Id               string    `json:"match_id"`
	MatchDateTimeUTC time.Time `json:"match_datetime_utc" gorm:"column:match_datetime_utc"`
	Home             string    `json:"home"`
	Away             string    `json:"away"`
	MatchDay         *int      `json:"match_day" gorm:"column:match_day;not null;default:-1"`
	CanHavePenalties bool      `json:"can_have_penalties" gorm:"column:can_have_penalties;not null;default:false"`
}

// Match stores full match data including final goals when available.
type Match struct {
	Id               string    `json:"match_id" gorm:"primarykey;column:match_id"`
	MatchDateTimeUTC time.Time `json:"match_datetime_utc" gorm:"column:match_datetime_utc"`
	Home             string    `json:"home"`
	Away             string    `json:"away"`
	HomeGoals        *int      `json:"home_goals"`
	AwayGoals        *int      `json:"away_goals"`
	MatchDay         *int      `json:"match_day" gorm:"column:match_day;not null;default:-1"`
	CanHavePenalties bool      `json:"can_have_penalties" gorm:"column:can_have_penalties;not null;default:false"`
	Penalties        *bool     `json:"penalties" gorm:"column:penalties"`
}
