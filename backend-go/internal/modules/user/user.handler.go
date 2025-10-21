package user

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/user/dtos"
	"incident-commander/pkg/errors"
	"incident-commander/pkg/middleware"
)

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (h *UserHandler) RegisterRoutes(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		r.Post("/", h.CreateUser)
		r.Get("/", h.GetAllUsers)
		r.Get("/{id}", h.GetUserByID)
		r.Put("/{id}", h.UpdateUser)
		r.Patch("/{id}", h.UpdateUser)
		r.Delete("/{id}", h.DeleteUser)
	})
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var input dtos.CreateUserInput

	if err := decodeJSON(r, &input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	output, err := h.service.CreateUser(r.Context(), input)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	log.Info().
		Int64("user_id", output.ID).
		Str("email", output.Email).
		Msg("user created via API")

	respondJSON(w, http.StatusCreated, output)
}

func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID inválido"))
		return
	}

	output, err := h.service.GetUserByID(r.Context(), id)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, output)
}

func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePagination(r)

	output, err := h.service.GetAllUsers(r.Context(), page, perPage)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, output)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID inválido"))
		return
	}

	var input dtos.UpdateUserInput
	if err := decodeJSON(r, &input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	output, err := h.service.UpdateUser(r.Context(), id, input)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	log.Info().Int64("user_id", id).Msg("user updated via API")

	respondJSON(w, http.StatusOK, output)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID inválido"))
		return
	}

	if err := h.service.DeleteUser(r.Context(), id); err != nil {
		middleware.HandleError(w, err)
		return
	}

	log.Info().Int64("user_id", id).Msg("user deleted via API")

	w.WriteHeader(http.StatusNoContent)
}
