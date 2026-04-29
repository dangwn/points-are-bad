package db

import (
	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func createMatchDateWhereClause(start, end *s.Date) (string, []interface{}) {
	if start != nil {
		if end != nil {
			return "match_date BETWEEN ? AND ?", []interface{}{start, end}
		} else {
			return "match_date >= ?", []interface{}{start}
		}
	}
	if end != nil {
		return "match_date <= ?", []interface{}{end}
	}

	return "match_date is not NULL", []interface{}{}
}
