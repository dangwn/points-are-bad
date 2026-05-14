package db

import (
	"context"
	"errors"
	"time"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/timeutil"
	"github.com/google/uuid"
)

var matchModel s.Match

// CreateMatch inserts a new match and returns it.
func (d *Driver) CreateMatch(ctx context.Context, m s.MatchInfo) (*s.Match, error) {
	match := &s.Match{
		Id:               uuid.NewString(),
		MatchDateTimeUTC: m.MatchDateTimeUTC.UTC(),
		Home:             m.Home,
		Away:             m.Away,
		MatchDay:         m.MatchDay,
		CanHavePenalties: m.CanHavePenalties,
	}

	if result := d.db.WithContext(ctx).Create(match); result.Error != nil {
		return nil, result.Error
	} else if result.RowsAffected < 1 {
		return nil, errors.New("no rows affected when creating new match")
	}

	return match, nil
}

// DeleteMatchByID removes a match by ID.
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

// GetMatchByID returns a single match by ID.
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
	result := d.db.WithContext(ctx).Model(matchModel).Where(whereClause, args...).Order("match_datetime_utc ASC").Find(&matches)
	return matches, result.Error
}

// GetMatchesInDateRange returns full match records within the given date range.
func (d *Driver) GetMatchesInDateRange(ctx context.Context, start, end *s.Date) ([]s.Match, error) {
	var matches []s.Match
	whereClause, args := createMatchWhereClause(start, end, nil)
	result := d.db.WithContext(ctx).Where(whereClause, args...).Order("match_day ASC").Order("match_datetime_utc ASC").Find(&matches)
	return matches, result.Error
}

// GetAllMatchDays returns all non-negative match days in ascending order.
func (d *Driver) GetAllMatchDays(ctx context.Context) ([]int, error) {
	var matchDays []int
	result := d.db.WithContext(ctx).
		Model(matchModel).
		Where("match_day >= 0").
		Distinct("match_day").
		Order("match_day ASC").
		Pluck("match_day", &matchDays)
	return matchDays, result.Error
}

// GetAllMatchInfoByMatchDay returns all non-negative match-day fixtures ordered by kickoff.
func (d *Driver) GetAllMatchInfoByMatchDay(ctx context.Context) ([]s.MatchInfo, error) {
	var matches []s.MatchInfo
	result := d.db.WithContext(ctx).
		Model(matchModel).
		Where("match_day >= 0").
		Order("match_day ASC").
		Order("match_datetime_utc ASC").
		Find(&matches)
	return matches, result.Error
}

// GetMatchInfoByMatchDay returns non-admin match data for a specific match day.
func (d *Driver) GetMatchInfoByMatchDay(ctx context.Context, matchDay int) ([]s.MatchInfo, error) {
	var matches []s.MatchInfo
	result := d.db.WithContext(ctx).
		Model(matchModel).
		Where("match_day = ?", matchDay).
		Order("match_datetime_utc ASC").
		Find(&matches)
	return matches, result.Error
}

// GetMatchesByMatchDay returns full match rows for admin views on one match day.
func (d *Driver) GetMatchesByMatchDay(ctx context.Context, matchDay int) ([]s.Match, error) {
	var matches []s.Match
	result := d.db.WithContext(ctx).
		Model(matchModel).
		Where("match_day = ?", matchDay).
		Order("match_datetime_utc ASC").
		Find(&matches)
	return matches, result.Error
}

// GetMatchDaySelection returns current, next, and selected match day values.
func (d *Driver) GetMatchDaySelection(ctx context.Context, nowUTC time.Time, cutoffHoursBefore int) (*s.MatchDaySelection, error) {
	var matches []s.MatchInfo
	if err := d.db.WithContext(ctx).
		Model(matchModel).
		Where("match_day >= 0").
		Order("match_day ASC").
		Order("match_datetime_utc ASC").
		Find(&matches).Error; err != nil {
		return nil, err
	}

	selection := &s.MatchDaySelection{}
	if len(matches) == 0 {
		return selection, nil
	}

	hasLockedByMatchDay := map[int]bool{}
	hasOpenByMatchDay := map[int]bool{}
	orderedMatchDays := []int{}
	knownMatchDays := map[int]bool{}

	for _, match := range matches {
		if match.MatchDay == nil {
			continue
		}

		matchDay := *match.MatchDay
		if !knownMatchDays[matchDay] {
			knownMatchDays[matchDay] = true
			orderedMatchDays = append(orderedMatchDays, matchDay)
		}

		isLocked, err := timeutil.IsPredictionLockedUTC(nowUTC, match.MatchDateTimeUTC, cutoffHoursBefore)
		if err != nil {
			return nil, err
		}

		if isLocked {
			hasLockedByMatchDay[matchDay] = true
		} else {
			hasOpenByMatchDay[matchDay] = true
		}
	}

	var currentMatchDay *int
	for _, matchDay := range orderedMatchDays {
		if hasLockedByMatchDay[matchDay] {
			v := matchDay
			currentMatchDay = &v
		}
	}

	if currentMatchDay == nil {
		for _, matchDay := range orderedMatchDays {
			if hasOpenByMatchDay[matchDay] {
				v := matchDay
				currentMatchDay = &v
				break
			}
		}
	}

	selection.CurrentMatchDay = currentMatchDay
	if currentMatchDay == nil {
		return selection, nil
	}

	var nextMatchDay *int
	for _, matchDay := range orderedMatchDays {
		if matchDay > *currentMatchDay && hasOpenByMatchDay[matchDay] {
			v := matchDay
			nextMatchDay = &v
			break
		}
	}

	selection.NextMatchDay = nextMatchDay
	if hasOpenByMatchDay[*currentMatchDay] {
		selection.SelectedMatchDay = currentMatchDay
	} else {
		selection.SelectedMatchDay = nextMatchDay
	}

	return selection, nil
}

// UpdateMatch saves changes to an existing match.
func (d *Driver) UpdateMatch(ctx context.Context, m s.Match) error {
	m.MatchDateTimeUTC = m.MatchDateTimeUTC.UTC()
	result := d.db.WithContext(ctx).Save(&m)
	if err := result.Error; err != nil {
		return err
	}
	if result.RowsAffected < 1 {
		return errors.New("no rows updated")
	}
	return nil
}
