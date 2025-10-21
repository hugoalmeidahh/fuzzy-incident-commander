package errors

import "net/http"

type ValidationError struct {
	*BaseError
}

func NewValidationError(message string) *ValidationError {
	return &ValidationError{
		BaseError: NewBaseError(http.StatusBadRequest, message),
	}
}
