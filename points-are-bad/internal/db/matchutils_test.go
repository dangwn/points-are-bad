package db

import (
	"reflect"
	"testing"
	"time"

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
	startUTC := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	endExclusiveUTC := time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC)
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
			wantClause: "match_day = ? AND match_datetime_utc >= ? AND match_datetime_utc < ?",
			wantArgs:   []interface{}{matchDay, startUTC, endExclusiveUTC},
		},
		{
			name:       "match day with lower bound",
			start:      start,
			matchDay:   &matchDay,
			wantClause: "match_day = ? AND match_datetime_utc >= ?",
			wantArgs:   []interface{}{matchDay, startUTC},
		},
		{
			name:       "match day with upper bound",
			end:        end,
			matchDay:   &matchDay,
			wantClause: "match_day = ? AND match_datetime_utc < ?",
			wantArgs:   []interface{}{matchDay, endExclusiveUTC},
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
			wantClause: "match_datetime_utc >= ? AND match_datetime_utc < ?",
			wantArgs:   []interface{}{startUTC, endExclusiveUTC},
		},
		{
			name:       "date lower bound only",
			start:      start,
			wantClause: "match_datetime_utc >= ?",
			wantArgs:   []interface{}{startUTC},
		},
		{
			name:       "date upper bound only",
			end:        end,
			wantClause: "match_datetime_utc < ?",
			wantArgs:   []interface{}{endExclusiveUTC},
		},
		{
			name:       "no filters",
			wantClause: "match_datetime_utc is not NULL",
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
