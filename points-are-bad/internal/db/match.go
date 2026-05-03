package db

import (
	"errors"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/google/uuid"
)

var matchPlaceholder s.Match

// CreateMatch inserts a new match and returns it.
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

// DeleteMatchById removes a match by its ID.
func (d *Driver) DeleteMatchById(id string) error {
	result := d.db.Delete(&s.Match{Id: id})
	if err := result.Error; err != nil {
		return err
	}
	if result.RowsAffected < 1 {
		return errors.New("row not deleted")
	}
	return nil
}

// GetMatchById returns a single match by ID.
func (d *Driver) GetMatchById(id string) (*s.Match, error) {
	var match s.Match
	if err := d.db.First(&match, "match_id = ?", id).Error; err != nil {
		return nil, err
	}
	return &match, nil
}

// GetMatchInfoInDateRange returns match info (without goals) within the given date range.
func (d *Driver) GetMatchInfoInDateRange(start, end *s.Date) ([]s.MatchInfo, error) {
	var matches []s.MatchInfo
	whereClause, args := createMatchDateWhereClause(start, end)
	result := d.db.Model(matchPlaceholder).Where(whereClause, args...).Order("match_date").Find(&matches)
	return matches, result.Error
}

// GetMatchesInDateRange returns full match records within the given date range.
func (d *Driver) GetMatchesInDateRange(start, end *s.Date) ([]s.Match, error) {
	var matches []s.Match
	whereClause, args := createMatchDateWhereClause(start, end)
	result := d.db.Where(whereClause, args...).Order("match_date").Find(&matches)
	return matches, result.Error
}

// UpdateMatch saves changes to an existing match.
func (d *Driver) UpdateMatch(m s.Match) error {
	result := d.db.Save(&m)
	if err := result.Error; err != nil {
		return err
	}
	if result.RowsAffected < 1 {
		return errors.New("rows affected less than one")
	}
	return nil
}
