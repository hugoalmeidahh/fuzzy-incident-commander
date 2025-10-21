package errors

import "net/http"

type ForbiddenError struct {
	*BaseError
}

func NewForbiddenError(message string) *ForbiddenError {
	return &ForbiddenError{
		BaseError: NewBaseError(http.StatusForbidden, message),
	}
}
