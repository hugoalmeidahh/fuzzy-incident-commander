package incident

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/incident/dtos"
	"incident-commander/pkg/errors"
	pkgJWT "incident-commander/pkg/jwt"
	"incident-commander/pkg/middleware"
)

type IncidentHandler struct {
	service IncidentService
}

func NewIncidentHandler(service IncidentService) *IncidentHandler {
	return &IncidentHandler{service: service}
}

func (h *IncidentHandler) RegisterRoutes(r chi.Router) {
	r.Route("/incidents", func(r chi.Router) {
		r.Post("/", h.CreateIncident)
		r.Get("/", h.GetIncidentsByAccount)
		r.Get("/{id}", h.GetIncidentByID)
		r.Put("/{id}", h.UpdateIncident)
		r.Patch("/{id}", h.UpdateIncident)
		r.Delete("/{id}", h.DeleteIncident)
	})
}

func (h *IncidentHandler) CreateIncident(w http.ResponseWriter, r *http.Request) {
	accountID, ok := getAccountIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("conta não identificada"))
		return
	}

	userID, ok := getUserIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("usuário não autenticado"))
		return
	}

	var input dtos.CreateIncidentInput
	if err := decodeJSON(r, &input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	output, err := h.service.CreateIncident(r.Context(), accountID, userID, input)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	log.Info().Int64("incident_id", output.ID).Msg("incident created via API")
	respondJSON(w, http.StatusCreated, output)
}

func (h *IncidentHandler) GetIncidentsByAccount(w http.ResponseWriter, r *http.Request) {
	accountID, ok := getAccountIDFromContext(r)
	if !ok {
		middleware.HandleError(w, errors.NewUnauthorizedError("conta não identificada"))
		return
	}

	page, perPage := parsePagination(r)

	filters := dtos.GetAllIncidentsInput{
		Status:   r.URL.Query().Get("status"),
		Priority: r.URL.Query().Get("priority"),
		Search:   r.URL.Query().Get("search"),
	}

	if v := r.URL.Query().Get("start_date"); v != "" {
		if ts, err := time.Parse(time.RFC3339, v); err == nil {
			filters.StartDate = &ts
		}
	}
	if v := r.URL.Query().Get("end_date"); v != "" {
		if ts, err := time.Parse(time.RFC3339, v); err == nil {
			filters.EndDate = &ts
		}
	}

	output, err := h.service.GetIncidentsByAccountIDFiltered(r.Context(), accountID, page, perPage, filters)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, output)
}

func (h *IncidentHandler) GetIncidentByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		middleware.HandleError(w, errors.NewValidationError("ID inválido"))
		return
	}

	output, err := h.service.GetIncidentByID(r.Context(), id)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, output)
}

func (h *IncidentHandler) UpdateIncident(w http.ResponseWriter, r *http.Request) {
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

	var input dtos.UpdateIncidentInput
	if err := decodeJSON(r, &input); err != nil {
		log.Error().Err(err).Msg("failed to decode request body")
		middleware.HandleError(w, errors.NewValidationError("dados inválidos"))
		return
	}

	output, err := h.service.UpdateIncident(r.Context(), id, userID, input)
	if err != nil {
		middleware.HandleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, output)
}

func (h *IncidentHandler) DeleteIncident(w http.ResponseWriter, r *http.Request) {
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

	err = h.service.DeleteIncident(r.Context(), id, userID)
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

func getAccountIDFromContext(r *http.Request) (int64, bool) {
	payload, ok := r.Context().Value("user").(*pkgJWT.EncryptedPayload)
	if !ok {
		return 0, false
	}
	return payload.AccountID, true
}
