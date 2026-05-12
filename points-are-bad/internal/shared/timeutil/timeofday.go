package timeutil

import (
	"fmt"
	"strings"
	"time"
)

// NormalizeHHMM validates a time string and returns it as HH:MM.
func NormalizeHHMM(value string) (string, error) {
	hour, minute, err := parseHHMMOrHHMMSS(value)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%02d:%02d", hour, minute), nil
}

// PredictionLockTimeUTC returns the UTC timestamp when predictions lock for a match.
func PredictionLockTimeUTC(matchDateTimeUTC time.Time, cutoffTimeUTC string) (time.Time, error) {
	if matchDateTimeUTC.IsZero() {
		return time.Time{}, fmt.Errorf("match_datetime_utc is required")
	}

	matchStartUTC := matchDateTimeUTC.UTC()
	hour, minute, err := parseHHMMOrHHMMSS(cutoffTimeUTC)
	if err != nil {
		return time.Time{}, err
	}

	dayCutoffUTC := time.Date(
		matchStartUTC.Year(),
		matchStartUTC.Month(),
		matchStartUTC.Day(),
		hour,
		minute,
		0,
		0,
		time.UTC,
	)

	if dayCutoffUTC.Before(matchStartUTC) {
		return dayCutoffUTC, nil
	}

	return matchStartUTC, nil
}

// IsPredictionLockedUTC reports whether a match is locked at the given UTC time.
func IsPredictionLockedUTC(nowUTC time.Time, matchDateTimeUTC time.Time, cutoffTimeUTC string) (bool, error) {
	lockAtUTC, err := PredictionLockTimeUTC(matchDateTimeUTC, cutoffTimeUTC)
	if err != nil {
		return false, err
	}

	return !nowUTC.UTC().Before(lockAtUTC), nil
}

func parseHHMMOrHHMMSS(value string) (int, int, error) {
	trimmedValue := strings.TrimSpace(value)
	for _, layout := range []string{"15:04", "15:04:05"} {
		parsed, err := time.Parse(layout, trimmedValue)
		if err == nil {
			return parsed.Hour(), parsed.Minute(), nil
		}
	}

	return 0, 0, fmt.Errorf("invalid time of day: %q", value)
}
