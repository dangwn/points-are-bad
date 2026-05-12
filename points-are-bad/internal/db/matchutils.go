package db

import (
	"time"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func dateStartUTC(value *s.Date) time.Time {
	t := time.Time(*value).UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func nextDateStartUTC(value *s.Date) time.Time {
	return dateStartUTC(value).AddDate(0, 0, 1)
}

func createMatchWhereClause(start, end *s.Date, matchDay *int) (string, []interface{}) {
	if matchDay != nil {
		switch {
		case start != nil && end != nil:
			return "match_day = ? AND match_datetime_utc >= ? AND match_datetime_utc < ?", []interface{}{*matchDay, dateStartUTC(start), nextDateStartUTC(end)}
		case start != nil:
			return "match_day = ? AND match_datetime_utc >= ?", []interface{}{*matchDay, dateStartUTC(start)}
		case end != nil:
			return "match_day = ? AND match_datetime_utc < ?", []interface{}{*matchDay, nextDateStartUTC(end)}
		default:
			return "match_day = ?", []interface{}{*matchDay}
		}
	}

	switch {
	case start != nil && end != nil:
		return "match_datetime_utc >= ? AND match_datetime_utc < ?", []interface{}{dateStartUTC(start), nextDateStartUTC(end)}
	case start != nil:
		return "match_datetime_utc >= ?", []interface{}{dateStartUTC(start)}
	case end != nil:
		return "match_datetime_utc < ?", []interface{}{nextDateStartUTC(end)}
	default:
		return "match_datetime_utc is not NULL", []interface{}{}
	}
}
