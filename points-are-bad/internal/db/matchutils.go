package db

import (
	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func createMatchDateWhereClause(start, end *s.Date) (string, []interface{}) {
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
