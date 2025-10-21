package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
)

type TokenValidator interface {
	ValidateTokenForMiddleware(tokenString string) (interface{}, error)
}

func JWTAuthMiddleware(jwtService TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				log.Warn().Msg("token not provided")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"unauthorized","message":"Token não fornecido"}`))
				return
			}

			if !strings.HasPrefix(authHeader, "Bearer ") {
				log.Warn().Msg("invalid token format")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"unauthorized","message":"Formato de token inválido"}`))
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")

			payload, err := jwtService.ValidateTokenForMiddleware(tokenString)
			if err != nil {
				log.Warn().Err(err).Msg("invalid token")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"unauthorized","message":"Token inválido ou expirado"}`))
				return
			}

			ctx := context.WithValue(r.Context(), "user", payload)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
