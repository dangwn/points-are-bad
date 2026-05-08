package db

import (
	"reflect"
	"testing"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func mustDate(t *testing.T, raw string) *s.Date {
	t.Helper()

	d := &s.Date{}
	if err := d.UnmarshalText([]byte(raw)); err != nil {
		t.Fatalf("d.UnmarshalText(%q) error = %v", raw, err)
	}

	return d
}

func TestCreateMatchWhereClause(t *testing.T) {
	start := mustDate(t, "2026-05-01")
	end := mustDate(t, "2026-05-07")
	matchDay := 3

	tests := []struct {
		name       string
		start      *s.Date
		end        *s.Date
		matchDay   *int
		wantClause string
		wantArgs   []interface{}
	}{
		{
			name:       "match day with bounded range",
			start:      start,
			end:        end,
			matchDay:   &matchDay,
			wantClause: "match_day = ? AND match_date BETWEEN ? AND ?",
			wantArgs:   []interface{}{matchDay, start, end},
		},
		{
			name:       "match day with lower bound",
			start:      start,
			matchDay:   &matchDay,
			wantClause: "match_day = ? AND match_date >= ?",
			wantArgs:   []interface{}{matchDay, start},
		},
		{
			name:       "match day with upper bound",
			end:        end,
			matchDay:   &matchDay,
			wantClause: "match_day = ? AND match_date <= ?",
			wantArgs:   []interface{}{matchDay, end},
		},
		{
			name:       "match day only",
			matchDay:   &matchDay,
			wantClause: "match_day = ?",
			wantArgs:   []interface{}{matchDay},
		},
		{
			name:       "date range without match day",
			start:      start,
			end:        end,
			wantClause: "match_date BETWEEN ? AND ?",
			wantArgs:   []interface{}{start, end},
		},
		{
			name:       "date lower bound only",
			start:      start,
			wantClause: "match_date >= ?",
			wantArgs:   []interface{}{start},
		},
		{
			name:       "date upper bound only",
			end:        end,
			wantClause: "match_date <= ?",
			wantArgs:   []interface{}{end},
		},
		{
			name:       "no filters",
			wantClause: "match_date is not NULL",
			wantArgs:   []interface{}{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotClause, gotArgs := createMatchWhereClause(tc.start, tc.end, tc.matchDay)
			if gotClause != tc.wantClause {
				t.Fatalf("createMatchWhereClause() clause = %q, want %q", gotClause, tc.wantClause)
			}

			if !reflect.DeepEqual(gotArgs, tc.wantArgs) {
				t.Fatalf("createMatchWhereClause() args = %#v, want %#v", gotArgs, tc.wantArgs)
			}
		})
	}
}
