package schema

type Score struct {
	Points        int  `json:"points"`
	CorrectScores int  `json:"correct_scores"`
	LargestError  int  `json:"largest_error"`
	Position      *int `json:"position"`
}

type LeaderboardUser struct {
	Points        int    `json:"points"`
	CorrectScores int    `json:"correct_scores"`
	LargestError  int    `json:"largest_error"`
	Position      *int   `json:"position"`
	Username      string `json:"username"`
}

type LimitOffset struct {
	Limit  int `json:"limit" query:"limit" form:"limit"`
	Offset int `json:"offset" query:"offset" form:"offset"`
}
