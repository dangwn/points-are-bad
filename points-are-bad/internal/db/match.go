package db

import (
	"errors"

	"github.com/google/uuid"
	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

var matchPlaceHolder s.Match

func (d *Driver) CreateMatch(m s.MatchInfo) (*s.Match, error) {
	match := &s.Match{
		Id:   uuid.NewString(),
		Date: m.Date,
		Home: m.Home,
		Away: m.Away,
	}

	if result := d.db.Create(match); result.Error != nil {
		return nil, result.Error
	} else if result.RowsAffected < 1 {
		return nil, errors.New("no rows affected when creating new match")
	}

	return match, nil
}

func (d *Driver) DeleteMatchById(id string) error {
	result := d.db.Delete(&s.Match{Id: id})
	if err := result.Error; err != nil {
		return err
	} else if result.RowsAffected < 1 {
		return errors.New("row not deleted")
	}
	return nil
}

func (d *Driver) GetMatchById(id string) (*s.Match, error) {
	var match s.Match

	if err := d.db.First(&match, "match_id = ?", id).Error; err != nil {
		return nil, err
	}

	return &match, nil
}

// Formerly getMatchesInDateRange
func (d *Driver) GetMatchInfoInDateRange(start, end *s.Date) ([]s.MatchInfo, error) {
	var matches []s.MatchInfo
	whereClause, args := createMatchDateWhereClause(start, end)

	result := d.db.Model(matchPlaceHolder).Where(whereClause, args...).Order("match_date").Find(&matches)
	return matches, result.Error
}

// Formerly getFullMatchesInDateRange
func (d *Driver) GetMatchesInDateRange(start, end *s.Date) ([]s.Match, error) {
	var matches []s.Match
	whereClause, args := createMatchDateWhereClause(start, end)

	result := d.db.Where(whereClause, args...).Order("match_date").Find(&matches)
	return matches, result.Error
}

func (d *Driver) UpdateMatch(m s.Match) error {
	result := d.db.Save(&m)
	if err := result.Error; err != nil {
		return err
	} else if result.RowsAffected < 1 {
		return errors.New("rows affected less than one")
	}
	return nil
}
