package errors

import "net/http"

type UnauthorizedError struct {
	*BaseError
}

func NewUnauthorizedError(message string) *UnauthorizedError {
	return &UnauthorizedError{
		BaseError: NewBaseError(http.StatusUnauthorized, message),
	}
}
