package errors

import "fmt"

// ErrorType defines the strict error taxonomy.
type ErrorType string

const (
	ErrInvalidURL             ErrorType = "invalid_url"
	ErrUnsupportedScheme      ErrorType = "unsupported_scheme"
	ErrTimeout                ErrorType = "timeout"
	ErrConnectionFailed       ErrorType = "connection_failed"
	ErrTLSError               ErrorType = "tls_error"
	ErrRedirectLimitExceeded  ErrorType = "redirect_limit_exceeded"
	ErrMaxBytesExceeded       ErrorType = "max_bytes_exceeded"
	ErrTooManyRequests        ErrorType = "too_many_requests"
	ErrInternalError          ErrorType = "internal_error"
	ErrMethodNotAllowed       ErrorType = "method_not_allowed"
	ErrBadRequest             ErrorType = "bad_request"
)

// AppError is the structured error return.
type AppError struct {
	Type    ErrorType
	Message string
	Cause   error
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// Unwrap allows errors.Is/As to work.
func (e *AppError) Unwrap() error {
	return e.Cause
}

// New creates a new AppError.
func New(t ErrorType, msg string, cause error) *AppError {
	return &AppError{
		Type:    t,
		Message: msg,
		Cause:   cause,
	}
}
