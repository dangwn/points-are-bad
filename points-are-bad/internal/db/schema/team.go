package schema

// Team is the persisted team model.
type Team struct {
	Id          string  `json:"team_id" gorm:"primarykey;column:team_id"`
	TeamName    string  `json:"team_name" gorm:"column:team_name;uniqueIndex;not null"`
	AtkStrength float64 `json:"atk_strength" gorm:"column:atk_strength;not null;default:0;check:atk_strength >= 0"`
	DefStrength float64 `json:"def_strength" gorm:"column:def_strength;not null;default:0;check:def_strength >= 0"`
}

// NewTeam is the request payload for creating a team.
type NewTeam struct {
	TeamName    string  `json:"team_name"`
	AtkStrength float64 `json:"atk_strength"`
	DefStrength float64 `json:"def_strength"`
}

// TeamIdOnly is a query projection for delete operations.
type TeamIdOnly struct {
	Id string `json:"team_id" query:"team_id" form:"team_id"`
}
