package auth

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/auth/dtos"
	"incident-commander/pkg/errors"
	"incident-commander/pkg/middleware"
)

type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(service AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) RegisterRoutes(r chi.Router) {
	r.Post("/login", h.Login)
	r.Post("/register", h.Register)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input dtos.LoginInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	input.Sanitize()

	output, err := h.service.Login(r.Context(), input)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	log.Info().
		Str("email", input.Email).
		Interface("output", output).
		Msg("user logged in via API")
	respondJSON(w, http.StatusOK, output)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input dtos.RegisterInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	input.Sanitize()

	if err := input.Validate(); err != nil {
		middleware.HandleError(w, errors.NewValidationError("dados inválidos: "+err.Error()))
		return
	}

	output, err := h.service.Register(r.Context(), input)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	log.Info().Str("email", input.Email).Msg("user registered via API")
	respondJSON(w, http.StatusCreated, output)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
