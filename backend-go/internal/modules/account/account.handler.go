package account

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/account/dtos"
	"incident-commander/pkg/errors"
	"incident-commander/pkg/middleware"
)

type AccountHandler struct {
	service AccountService
}

func NewAccountHandler(service AccountService) *AccountHandler {
	return &AccountHandler{service: service}
}

func (h *AccountHandler) RegisterRoutes(r chi.Router) {
	r.Route("/accounts", func(r chi.Router) {
		r.Post("/", h.CreateAccount)
		r.Get("/", h.GetAccountsByUser)
		r.Get("/{id}", h.GetAccountByID)
		r.Put("/{id}", h.UpdateAccount)
		r.Patch("/{id}", h.UpdateAccount)
		r.Delete("/{id}", h.DeleteAccount)

		r.Post("/{id}/members", h.AddMember)
		r.Get("/{id}/members", h.GetMembers)
		r.Patch("/{id}/members/{userId}", h.UpdateMemberRole)
		r.Delete("/{id}/members/{userId}", h.RemoveMember)
	})
}

func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	var input dtos.CreateAccountInput
	if err := decodeJSON(r, &input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	output, err := h.service.CreateAccount(r.Context(), userID, input)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	log.Info().Int64("account_id", output.ID).Msg("account created via API")
	respondJSON(w, http.StatusCreated, output)
}

func (h *AccountHandler) GetAccountsByUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	page, perPage := parsePagination(r)

	output, err := h.service.GetAccountsByUserID(r.Context(), userID, page, perPage)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, output)
}

func (h *AccountHandler) GetAccountByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID inválido"))
		return
	}

	output, err := h.service.GetAccountByID(r.Context(), id)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, output)
}

func (h *AccountHandler) UpdateAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID inválido"))
		return
	}

	var input dtos.UpdateAccountInput
	if err := decodeJSON(r, &input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	output, err := h.service.UpdateAccount(r.Context(), id, userID, input)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	log.Info().Int64("account_id", id).Msg("account updated via API")
	respondJSON(w, http.StatusOK, output)
}

func (h *AccountHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID inválido"))
		return
	}

	if err := h.service.DeleteAccount(r.Context(), id, userID); err != nil {
		middleware.HandleError(w, err)
		return
	}

	log.Info().Int64("account_id", id).Msg("account deleted via API")
	w.WriteHeader(http.StatusNoContent)
}
