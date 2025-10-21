package errors

import (
	"fmt"
	"strings"
)

type Error interface {
	error
	HTTPCode() int
	Message() string
}

type BaseError struct {
	httpCode int
	message  string
}

func NewBaseError(httpCode int, message string) *BaseError {
	return &BaseError{
		httpCode: httpCode,
		message:  sanitizeMessage(message),
	}
}

func (e *BaseError) Error() string {
	return e.message
}

func (e *BaseError) HTTPCode() int {
	return e.httpCode
}

func (e *BaseError) Message() string {
	return e.message
}

func sanitizeMessage(message string) string {
	message = strings.ReplaceAll(message, "\n", " ")
	for strings.Contains(message, "  ") {
		message = strings.ReplaceAll(message, "  ", " ")
	}
	return strings.TrimSpace(message)
}

func (e *BaseError) Format() string {
	return fmt.Sprintf("HTTP %d: %s", e.httpCode, e.message)
}
