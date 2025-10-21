package errors

import "net/http"

type InternalError struct {
	*BaseError
}

func NewInternalError(message string) *InternalError {
	return &InternalError{
		BaseError: NewBaseError(http.StatusInternalServerError, message),
	}
}
