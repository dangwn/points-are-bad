package functools

import (
	"os"
	"strconv"
	"strings"
	"time"
)

func conv[T any](val string, fallback T) T {
	var convVal interface{}

	switch any(fallback).(type) {
	case string:
		convVal = any(val)
	case int:
		if v, err := strconv.Atoi(val); err == nil {
			convVal = v
		}
	case bool:
		if v, err := strconv.ParseBool(val); err == nil {
			convVal = v
		}
	case float32:
		if v, err := strconv.ParseFloat(val, 32); err == nil {
			convVal = v
		}
	case float64:
		if v, err := strconv.ParseFloat(val, 64); err == nil {
			convVal = v
		}
	case []string:
		convVal = strings.Split(val, ",")
	case []byte:
		convVal = []byte(val)
	case time.Duration:
		if v, err := strconv.Atoi(val); err == nil {
			convVal = time.Duration(v)
		}
	}

	if convVal != nil {
		if ret, ok := convVal.(T); ok {
			return ret
		}
	}
	return fallback
}

// GetEnv reads an environment variable by key and converts it to the type of the fallback value.
func GetEnv[T any](key string, fallback T) T {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	return conv(val, fallback)
}
