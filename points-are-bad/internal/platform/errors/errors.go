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

func (e BaseError) Error() string       { return "BaseError: " + string(e) }
func (e PABCompileError) Error() string { return "PABCompileError: " + string(e) }
func (e PABConfigError) Error() string  { return "PABConfigError: " + string(e) }
func (e RedisError) Error() string      { return "RedisError: " + string(e) }
func (e RequestsError) Error() string   { return "RequestsError: " + string(e) }
func (e RouterError) Error() string     { return "RouterError: " + string(e) }
