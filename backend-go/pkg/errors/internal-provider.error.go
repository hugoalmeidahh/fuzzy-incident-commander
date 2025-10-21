package errors

import "net/http"

type InternalProviderError struct {
	*BaseError
}

func NewInternalProviderError(message string) *InternalProviderError {
	return &InternalProviderError{
		BaseError: NewBaseError(http.StatusInternalServerError, message),
	}
}
