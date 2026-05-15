package db

import (
	"context"
	"errors"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

// CreateTeam inserts a new team and returns it.
func (d *Driver) CreateTeam(ctx context.Context, teamName string, atkStrength, defStrength float64) (*s.Team, error) {
	team := &s.Team{
		Id:          uuid.NewString(),
		TeamName:    teamName,
		AtkStrength: atkStrength,
		DefStrength: defStrength,
	}

	if result := d.db.WithContext(ctx).Create(team); result.Error != nil {
		return nil, result.Error
	} else if result.RowsAffected < 1 {
		return nil, errors.New("no rows affected when creating new team")
	}

	return team, nil
}

// GetAllTeams returns all teams ordered alphabetically by name.
func (d *Driver) GetAllTeams(ctx context.Context) ([]s.Team, error) {
	var teams []s.Team
	if err := d.db.WithContext(ctx).Order("team_name ASC").Find(&teams).Error; err != nil {
		return nil, err
	}
	return teams, nil
}

// GetTeamByID returns a single team by its ID.
func (d *Driver) GetTeamByID(ctx context.Context, id string) (*s.Team, error) {
	var team s.Team
	if err := d.db.WithContext(ctx).Where("team_id = ?", id).First(&team).Error; err != nil {
		return nil, err
	}
	return &team, nil
}

// UpdateTeam updates an existing team's fields.
func (d *Driver) UpdateTeam(ctx context.Context, team s.Team) error {
	result := d.db.WithContext(ctx).Model(&s.Team{}).Where("team_id = ?", team.Id).Updates(map[string]interface{}{
		"team_name":    team.TeamName,
		"atk_strength": team.AtkStrength,
		"def_strength": team.DefStrength,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected < 1 {
		return errors.New("no team found with given id")
	}
	return nil
}

// DeleteTeamByID removes a team by its ID.
func (d *Driver) DeleteTeamByID(ctx context.Context, id string) error {
	result := d.db.WithContext(ctx).Delete(&s.Team{Id: id})
	if err := result.Error; err != nil {
		return err
	}
	if result.RowsAffected < 1 {
		return errors.New("no team found with given id")
	}
	return nil
}

// UpsertTeams creates or updates teams by name.
func (d *Driver) UpsertTeams(ctx context.Context, teams []s.Team) (int64, error) {
	if len(teams) == 0 {
		return 0, nil
	}

	result := d.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "team_name"}},
		DoUpdates: clause.AssignmentColumns([]string{"atk_strength", "def_strength"}),
	}).Create(&teams)
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
