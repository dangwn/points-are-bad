package schema

import "encoding/json"

type MatchIdOnly struct {
	Id string `json:"match_id" query:"match_id" form:"match_id" gorm:"primarykey;column:match_id"`
}

// Formerly MatchWithoutGoals
type MatchInfo struct {
	Date *Date  `json:"match_date" gorm:"column:match_date"`
	Home string `json:"home"`
	Away string `json:"away"`
}

func (m MatchInfo) MarshalBinary() ([]byte, error) {
	return json.Marshal(m)
}

func (m *MatchInfo) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, m)
}

// Formerly MatchWithId
type MatchWithoutGoals struct {
	Id   string `json:"match_id"`
	Date *Date  `json:"match_date"`
	Home string `json:"home"`
	Away string `json:"away"`
}

type Match struct {
	Id        string `json:"match_id" gorm:"primarykey;column:match_id"`
	Date      *Date  `json:"match_date" gorm:"column:match_date"`
	Home      string `json:"home"`
	Away      string `json:"away"`
	HomeGoals *int   `json:"home_goals"`
	AwayGoals *int   `json:"away_goals"`
}
