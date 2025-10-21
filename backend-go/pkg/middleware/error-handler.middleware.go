package middleware

import (
	"net/http"

	"incident-commander/pkg/errors"
)

func ErrorHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}

func HandleError(w http.ResponseWriter, err error) {
	if customErr, ok := err.(errors.Error); ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(customErr.HTTPCode())
		w.Write([]byte(`{"error":"` + getErrorCode(customErr) + `","message":"` + customErr.Message() + `"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte(`{"error":"internal_error","message":"Erro interno do servidor"}`))
}

func getErrorCode(err errors.Error) string {
	switch err.(type) {
	case *errors.NotFoundError:
		return "not_found"
	case *errors.ValidationError:
		return "validation_error"
	case *errors.UnauthorizedError:
		return "unauthorized"
	case *errors.ForbiddenError:
		return "forbidden"
	case *errors.DuplicatedEntityError:
		return "duplicated_entity"
	case *errors.InternalProviderError:
		return "internal_provider_error"
	default:
		return "internal_error"
	}
}
