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

func (h *AccountHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	accountID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		log.Error().Err(err).Msg("invalid account id")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"bad_request","message":"ID da conta inválido"}`))
		return
	}

	userID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	var input dtos.AddMemberInput
	if err := decodeJSON(r, &input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	member, err := h.service.AddMember(r.Context(), accountID, userID, input)
	if err != nil {
		log.Error().Err(err).Msg("failed to add member")
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, member)
}

func (h *AccountHandler) GetMembers(w http.ResponseWriter, r *http.Request) {
	accountID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID da conta inválido"))
		return
	}

	members, err := h.service.GetMembers(r.Context(), accountID)
	if err != nil {
		log.Error().Err(err).Msg("failed to get members")
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"members": members,
	})
}

func (h *AccountHandler) UpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	accountID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID da conta inválido"))
		return
	}

	memberUserID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID do usuário inválido"))
		return
	}

	requestingUserID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	var input dtos.UpdateMemberRoleInput
	if err := decodeJSON(r, &input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	member, err := h.service.UpdateMemberRole(r.Context(), accountID, memberUserID, requestingUserID, input)
	if err != nil {
		log.Error().Err(err).Msg("failed to update member role")
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, member)
}

func (h *AccountHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	accountID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID da conta inválido"))
		return
	}

	memberUserID, err := strconv.ParseInt(chi.URLParam(r, "userId"), 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID do usuário inválido"))
		return
	}

	requestingUserID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	err = h.service.RemoveMember(r.Context(), accountID, memberUserID, requestingUserID)
	if err != nil {
		log.Error().Err(err).Msg("failed to remove member")
		middleware.HandleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
