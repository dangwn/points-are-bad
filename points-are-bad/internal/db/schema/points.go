package schema

// Score contains ranking metrics for a single user.
type Score struct {
	Points        int  `json:"points"`
	CorrectScores int  `json:"correct_scores"`
	LargestError  int  `json:"largest_error"`
	Position      *int `json:"position"`
}

// LeaderboardUser is a leaderboard entry with username and score details.
type LeaderboardUser struct {
	Points        int    `json:"points"`
	CorrectScores int    `json:"correct_scores"`
	LargestError  int    `json:"largest_error"`
	Position      *int   `json:"position"`
	Username      string `json:"username"`
}

// LimitOffset controls paginated list responses.
type LimitOffset struct {
	Limit  int `json:"limit" query:"limit" form:"limit"`
	Offset int `json:"offset" query:"offset" form:"offset"`
}
