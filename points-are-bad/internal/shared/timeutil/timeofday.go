package timeutil

import (
	"fmt"
	"time"
)

// PredictionLockTimeUTC returns the UTC timestamp when predictions lock for a match.
func PredictionLockTimeUTC(matchDateTimeUTC time.Time, cutoffHoursBefore int) (time.Time, error) {
	if matchDateTimeUTC.IsZero() {
		return time.Time{}, fmt.Errorf("match_datetime_utc is required")
	}
	return matchDateTimeUTC.UTC().Add(-time.Duration(cutoffHoursBefore) * time.Hour), nil
}

// IsPredictionLockedUTC reports whether a match is locked at the given UTC time.
func IsPredictionLockedUTC(nowUTC time.Time, matchDateTimeUTC time.Time, cutoffHoursBefore int) (bool, error) {
	lockAt, err := PredictionLockTimeUTC(matchDateTimeUTC, cutoffHoursBefore)
	if err != nil {
		return false, err
	}
	return !nowUTC.UTC().Before(lockAt), nil
}
