package errors

import "errors"

var New = errors.New

type (
	BaseError       string
	PABCompileError string
	PABConfigError  string
	RedisError      string
	RequestsError   string
	RouterError     string
)

// Error returns the BaseError string.
func (e BaseError) Error() string { return "BaseError: " + string(e) }

// Error returns the PABCompileError string.
func (e PABCompileError) Error() string { return "PABCompileError: " + string(e) }

// Error returns the PABConfigError string.
func (e PABConfigError) Error() string { return "PABConfigError: " + string(e) }

// Error returns the RedisError string.
func (e RedisError) Error() string { return "RedisError: " + string(e) }

// Error returns the RequestsError string.
func (e RequestsError) Error() string { return "RequestsError: " + string(e) }

// Error returns the RouterError string.
func (e RouterError) Error() string { return "RouterError: " + string(e) }
