package account

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	pkgJWT "incident-commander/pkg/jwt"
)

func decodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func parsePagination(r *http.Request) (page, perPage int) {
	pageStr := r.URL.Query().Get("page")
	perPageStr := r.URL.Query().Get("per_page")

	page, _ = strconv.Atoi(pageStr)
	perPage, _ = strconv.Atoi(perPageStr)

	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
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

func generateSlug(name string) string {
	slug := strings.ToLower(name)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "'", "")
	return slug
}
