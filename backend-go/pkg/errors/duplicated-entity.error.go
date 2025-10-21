package errors

import "net/http"

type DuplicatedEntityError struct {
	*BaseError
}

func NewDuplicatedEntityError(message string) *DuplicatedEntityError {
	return &DuplicatedEntityError{
		BaseError: NewBaseError(http.StatusConflict, message),
	}
}
