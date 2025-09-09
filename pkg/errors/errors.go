package errors

import (
	"fmt"
	"net/http"
)

// Error represents a structured error response
type Error struct {
	StatusCode int    `json:"statusCode"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}

// Error implements the error interface
func (e Error) Error() string {
	return e.Message
}

// Error codes
const (
	ErrorValidationFailed = "VALIDATION_FAILED"
	ErrorInvalidInterval  = "INVALID_INTERVAL"
	ErrorInternalError    = "INTERNAL_ERROR"
	ErrorMigrationError   = "MIGRATION_ERROR"
)

// ValidationFailed creates a validation error
func ValidationFailed(message string) Error {
	return Error{
		StatusCode: http.StatusBadRequest,
		Code:       ErrorValidationFailed,
		Message:    message,
	}
}

// InvalidInterval creates an invalid interval error
func InvalidInterval(interval string) Error {
	return Error{
		StatusCode: http.StatusBadRequest,
		Code:       ErrorInvalidInterval,
		Message:    fmt.Sprintf("invalid interval '%s'. Supported: 1m, 5m, 15m, 1h", interval),
	}
}

// InternalError creates a generic internal server error
func InternalError(message string) Error {
	return Error{
		StatusCode: http.StatusInternalServerError,
		Code:       ErrorInternalError,
		Message:    message,
	}
}

// MigrationError creates a migration error
func MigrationError(message string) Error {
	return Error{
		StatusCode: http.StatusInternalServerError,
		Code:       ErrorMigrationError,
		Message:    fmt.Sprintf("migration error: %s", message),
	}
}
