package timeutil

import (
	"fmt"
	"strings"
	"time"
)

const dateLayout = "2006-01-02"

// NormalizeHHMM validates a time string and returns it as HH:MM.
func NormalizeHHMM(value string) (string, error) {
	hour, minute, err := parseHHMMOrHHMMSS(value)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%02d:%02d", hour, minute), nil
}

// CombineDateAndTimeUTC combines a YYYY-MM-DD date and HH:MM(/HH:MM:SS) time into a UTC timestamp.
func CombineDateAndTimeUTC(date, timeOfDay string) (time.Time, error) {
	trimmedDate := strings.TrimSpace(date)
	parsedDate, err := time.ParseInLocation(dateLayout, trimmedDate, time.UTC)
	if err != nil {
		return time.Time{}, err
	}

	hour, minute, err := parseHHMMOrHHMMSS(timeOfDay)
	if err != nil {
		return time.Time{}, err
	}

	return time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), hour, minute, 0, 0, time.UTC), nil
}

// PredictionLockTimeUTC returns the UTC timestamp when predictions lock for a match.
func PredictionLockTimeUTC(matchDate, matchTimeUTC, cutoffTimeUTC string) (time.Time, error) {
	matchStartUTC, err := CombineDateAndTimeUTC(matchDate, matchTimeUTC)
	if err != nil {
		return time.Time{}, err
	}

	dayCutoffUTC, err := CombineDateAndTimeUTC(matchDate, cutoffTimeUTC)
	if err != nil {
		return time.Time{}, err
	}

	if dayCutoffUTC.Before(matchStartUTC) {
		return dayCutoffUTC, nil
	}

	return matchStartUTC, nil
}

// IsPredictionLockedUTC reports whether a match is locked at the given UTC time.
func IsPredictionLockedUTC(nowUTC time.Time, matchDate, matchTimeUTC, cutoffTimeUTC string) (bool, error) {
	lockAtUTC, err := PredictionLockTimeUTC(matchDate, matchTimeUTC, cutoffTimeUTC)
	if err != nil {
		return false, err
	}

	return !nowUTC.Before(lockAtUTC), nil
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
