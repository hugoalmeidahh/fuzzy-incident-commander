package comment

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/comment/dtos"
	"incident-commander/pkg/errors"
	pkgJWT "incident-commander/pkg/jwt"
	"incident-commander/pkg/middleware"
)

type CommentHandler struct {
	service CommentService
}

func NewCommentHandler(service CommentService) *CommentHandler {
	return &CommentHandler{service: service}
}

func (h *CommentHandler) RegisterRoutes(r chi.Router) {
	r.Route("/incidents/{incidentId}/comments", func(r chi.Router) {
		r.Post("/", h.CreateComment)
		r.Get("/", h.GetCommentsByIncident)
		r.Get("/{id}", h.GetCommentByID)
		r.Put("/{id}", h.UpdateComment)
		r.Patch("/{id}", h.UpdateComment)
		r.Delete("/{id}", h.DeleteComment)
	})
}

func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	incidentID, err := strconv.ParseInt(chi.URLParam(r, "incidentId"), 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID do incidente inválido"))
		return
	}

	userID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	var input dtos.CreateCommentInput
	if err := decodeJSON(r, &input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	output, err := h.service.CreateComment(r.Context(), incidentID, userID, input)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	log.Info().Int64("comment_id", output.ID).Msg("comment created via API")
	respondJSON(w, http.StatusCreated, output)
}

func (h *CommentHandler) GetCommentsByIncident(w http.ResponseWriter, r *http.Request) {
	incidentID, err := strconv.ParseInt(chi.URLParam(r, "incidentId"), 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID do incidente inválido"))
		return
	}

	page, perPage := parsePagination(r)

	output, err := h.service.GetCommentsByIncidentID(r.Context(), incidentID, page, perPage)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, output)
}

func (h *CommentHandler) GetCommentByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID inválido"))
		return
	}

	output, err := h.service.GetCommentByID(r.Context(), id)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, output)
}

func (h *CommentHandler) UpdateComment(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID inválido"))
		return
	}

	userID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	var input dtos.UpdateCommentInput
	if err := decodeJSON(r, &input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	output, err := h.service.UpdateComment(r.Context(), id, userID, input)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, output)
}

func (h *CommentHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID inválido"))
		return
	}

	userID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	err = h.service.DeleteComment(r.Context(), id, userID)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}


func decodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func parsePagination(r *http.Request) (int, int) {
	pageStr := r.URL.Query().Get("page")
	perPageStr := r.URL.Query().Get("per_page")

	page := 1
	perPage := 10

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if perPageStr != "" {
		if pp, err := strconv.Atoi(perPageStr); err == nil && pp > 0 && pp <= 100 {
			perPage = pp
		}
	}

	return page, perPage
}

func getUserIDFromContext(r *http.Request) (int64, bool) {
	payload, ok := r.Context().Value("user").(*pkgJWT.EncryptedPayload)
	if !ok {
		return 0, false
	}
	return payload.UserID, true
}
