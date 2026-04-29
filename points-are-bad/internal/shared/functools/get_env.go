package functools

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Takes a string value and default value of any type, and tries to convert
// the string value to that type
// If the conversion fails, the default value is returned
// Works for values of type string, int, bool float32, float64, []string, []byte, time.Duration
func conv[T any](val string, _default T) T {
	var convVal interface{}

	switch any(_default).(type) {
	case string:
		convVal = any(val)
	case int:
		if intVal, err := strconv.Atoi(val); err == nil {
			convVal = intVal
		}
	case bool:
		if boolVal, err := strconv.ParseBool(val); err == nil {
			convVal = boolVal
		}
	case float32:
		if floatVal, err := strconv.ParseFloat(val, 32); err == nil {
			convVal = floatVal
		}
	case float64:
		if floatVal, err := strconv.ParseFloat(val, 64); err == nil {
			convVal = floatVal
		}
	case []string:
		convVal = strings.Split(val, ",")
	case []byte:
		convVal = []byte(val)
	case time.Duration:
		if intVal, err := strconv.Atoi(val); err == nil {
			convVal = time.Duration(intVal)
		}
	}

	if convVal != nil {
		if ret, ok := convVal.(T); ok {
			return ret
		}
	}
	return _default
}

// Loads environment variable for a given key and returns a default value if the
// variable does not exist
// Also attempts to convert the environment variable to the type of the default
func GetEnv[T any](key string, _default T) T {
	val, ok := os.LookupEnv(key)
	if !ok {
		return _default
	}

	return conv(val, _default)
}
