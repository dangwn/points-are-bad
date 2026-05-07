package db

import (
	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func createMatchDateWhereClause(start, end *s.Date) (string, []interface{}) {
	return createMatchWhereClause(start, end, nil)
}

func createMatchWhereClause(start, end *s.Date, matchDay *int) (string, []interface{}) {
	if matchDay != nil {
		switch {
		case start != nil && end != nil:
			return "match_day = ? AND match_date BETWEEN ? AND ?", []interface{}{*matchDay, start, end}
		case start != nil:
			return "match_day = ? AND match_date >= ?", []interface{}{*matchDay, start}
		case end != nil:
			return "match_day = ? AND match_date <= ?", []interface{}{*matchDay, end}
		default:
			return "match_day = ?", []interface{}{*matchDay}
		}
	}

	switch {
	case start != nil && end != nil:
		return "match_date BETWEEN ? AND ?", []interface{}{start, end}
	case start != nil:
		return "match_date >= ?", []interface{}{start}
	case end != nil:
		return "match_date <= ?", []interface{}{end}
	default:
		return "match_date is not NULL", []interface{}{}
	}
}
