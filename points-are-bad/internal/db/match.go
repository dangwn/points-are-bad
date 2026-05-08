package db

import (
	"context"
	"errors"
	"time"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/google/uuid"
)

var matchModel s.Match

// CreateMatch inserts a new match and returns it.
func (d *Driver) CreateMatch(ctx context.Context, m s.MatchInfo) (*s.Match, error) {
	match := &s.Match{
		Id:       uuid.NewString(),
		Date:     m.Date,
		Home:     m.Home,
		Away:     m.Away,
		MatchDay: m.MatchDay,
	}

	if result := d.db.WithContext(ctx).Create(match); result.Error != nil {
		return nil, result.Error
	} else if result.RowsAffected < 1 {
		return nil, errors.New("no rows affected when creating new match")
	}

	return match, nil
}

// DeleteMatchById removes a match by its ID.
func (d *Driver) DeleteMatchByID(ctx context.Context, id string) error {
	result := d.db.WithContext(ctx).Delete(&s.Match{Id: id})
	if err := result.Error; err != nil {
		return err
	}
	if result.RowsAffected < 1 {
		return errors.New("no rows deleted")
	}
	return nil
}

// GetMatchById returns a single match by ID.
func (d *Driver) GetMatchByID(ctx context.Context, id string) (*s.Match, error) {
	var match s.Match
	if err := d.db.WithContext(ctx).First(&match, "match_id = ?", id).Error; err != nil {
		return nil, err
	}
	return &match, nil
}

// GetMatchInfoInDateRange returns match info (without goals) within the given filters.
func (d *Driver) GetMatchInfoInDateRange(ctx context.Context, start, end *s.Date, matchDay *int) ([]s.MatchInfo, error) {
	var matches []s.MatchInfo
	whereClause, args := createMatchWhereClause(start, end, matchDay)
	result := d.db.WithContext(ctx).Model(matchModel).Where(whereClause, args...).Order("match_date").Find(&matches)
	return matches, result.Error
}

// GetMatchesInDateRange returns full match records within the given date range.
func (d *Driver) GetMatchesInDateRange(ctx context.Context, start, end *s.Date) ([]s.Match, error) {
	var matches []s.Match
	whereClause, args := createMatchWhereClause(start, end, nil)
	result := d.db.WithContext(ctx).Where(whereClause, args...).Order("match_day ASC").Order("match_date ASC").Find(&matches)
	return matches, result.Error
}

// GetMatchDaySelection returns current, next, and selected match day values for today.
func (d *Driver) GetMatchDaySelection(ctx context.Context, today *s.Date) (*s.MatchDaySelection, error) {
	todayDate, err := time.Parse("2006-01-02", today.String())
	if err != nil {
		return nil, err
	}

	var currentMatchDay *int
	err = d.db.WithContext(ctx).Model(matchModel).
		Select("match_day").
		Where("match_date <= ?", todayDate).
		Where("match_day >= 0").
		Order("match_day DESC").
		Limit(1).
		Scan(&currentMatchDay).Error
	if err != nil {
		return nil, err
	}

	if currentMatchDay == nil {
		err = d.db.WithContext(ctx).Model(matchModel).
			Select("match_day").
			Where("match_date >= ?", todayDate).
			Where("match_day >= 0").
			Order("match_day ASC").
			Limit(1).
			Scan(&currentMatchDay).Error
		if err != nil {
			return nil, err
		}
	}

	selection := &s.MatchDaySelection{
		CurrentMatchDay: currentMatchDay,
	}

	if currentMatchDay == nil {
		return selection, nil
	}

	var currentUpcomingCount int64
	err = d.db.WithContext(ctx).Model(matchModel).
		Where("match_day = ?", *currentMatchDay).
		Where("match_date >= ?", todayDate).
		Count(&currentUpcomingCount).Error
	if err != nil {
		return nil, err
	}

	var nextMatchDay *int
	err = d.db.WithContext(ctx).Model(matchModel).
		Select("match_day").
		Where("match_day > ?", *currentMatchDay).
		Where("match_date >= ?", todayDate).
		Where("match_day >= 0").
		Order("match_day ASC").
		Limit(1).
		Scan(&nextMatchDay).Error
	if err != nil {
		return nil, err
	}

	selection.NextMatchDay = nextMatchDay
	if currentUpcomingCount > 0 {
		selection.SelectedMatchDay = currentMatchDay
	} else {
		selection.SelectedMatchDay = nextMatchDay
	}
	return selection, nil
}

// UpdateMatch saves changes to an existing match.
func (d *Driver) UpdateMatch(ctx context.Context, m s.Match) error {
	result := d.db.WithContext(ctx).Save(&m)
	if err := result.Error; err != nil {
		return err
	}
	if result.RowsAffected < 1 {
		return errors.New("no rows updated")
	}
	return nil
}
