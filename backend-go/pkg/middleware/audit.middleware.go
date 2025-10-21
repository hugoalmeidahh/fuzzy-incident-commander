package middleware

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/audit"
)

func AuditMiddleware(auditService audit.AuditService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			var requestBody []byte
			if r.Body != nil {
				body, err := io.ReadAll(r.Body)
				if err == nil {
					requestBody = body
					r.Body = io.NopCloser(bytes.NewBuffer(body))
				}
			}

			responseWriter := &responseWriter{
				ResponseWriter: w,
				body:           &bytes.Buffer{},
			}

			next.ServeHTTP(responseWriter, r)

			executionTime := audit.MeasureExecutionTime(start)

			userID, accountID := audit.ExtractUserInfo(r)

			pathParams := extractPathParams(r)

			auditData := &audit.AuditData{
				Method:          r.Method,
				Path:            r.URL.Path,
				PathParams:      pathParams,
				StatusCode:      responseWriter.statusCode,
				RequestBody:     requestBody,
				ResponseBody:    responseWriter.body.Bytes(),
				UserID:          userID,
				AccountID:       accountID,
				IPAddress:       audit.GetIPAddress(r),
				UserAgent:       r.Header.Get("User-Agent"),
				ErrorMessage:    "",
				ExecutionTimeMs: executionTime,
			}

			if err := auditService.LogRequest(r.Context(), auditData); err != nil {
				log.Error().Err(err).Msg("failed to log audit")
			}
		})
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	body       *bytes.Buffer
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if rw.statusCode == 0 {
		rw.statusCode = http.StatusOK
	}
	rw.body.Write(b)
	return rw.ResponseWriter.Write(b)
}

func extractPathParams(r *http.Request) map[string]string {
	pathParams := make(map[string]string)

	if rctx := r.Context().Value("rctx"); rctx != nil {
		path := r.URL.Path

		if len(path) > 8 && path[:8] == "/api/v1/" {
			path = path[8:]
		}

		parts := splitPath(path)
		for i := 0; i < len(parts)-1; i += 2 {
			if i+1 < len(parts) {
				key := parts[i]
				value := parts[i+1]
				pathParams[key] = value
			}
		}
	}

	return pathParams
}

func splitPath(path string) []string {
	var parts []string
	var current string

	for _, char := range path {
		if char == '/' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}

	if current != "" {
		parts = append(parts, current)
	}

	return parts
}
