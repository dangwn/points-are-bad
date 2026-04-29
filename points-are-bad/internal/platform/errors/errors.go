package errors

import "errors"

type (
	BaseError       string
	PABCompileError string
	PABConfigError  string
	RedisError      string
	RequestsError   string
	RouterError     string
)

var New func(string) error = errors.New

func (e BaseError) Error() string {
	return "BaseError: " + string(e)
}

func (e PABCompileError) Error() string {
	return "PABCompileError: " + string(e)
}

func (e PABConfigError) Error() string {
	return "PABConfigError: " + string(e)
}

func (e RedisError) Error() string {
	return "RedisError: " + string(e)
}

func (e RequestsError) Error() string {
	return "RequestsError: " + string(e)
}

func (e RouterError) Error() string {
	return "RouterError: " + string(e)
}
