package errors

import "errors"

var New = errors.New

// BaseError is a generic application error type.
type BaseError string

// PABCompileError represents API compilation failures.
type PABCompileError string

// PABConfigError represents invalid runtime configuration.
type PABConfigError string

// RedisError represents Redis client failures.
type RedisError string

// RequestsError represents outbound HTTP request failures.
type RequestsError string

// RouterError represents route registration failures.
type RouterError string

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
