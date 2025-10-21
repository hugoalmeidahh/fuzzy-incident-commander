package audit

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	pkgJWT "incident-commander/pkg/jwt"
)

type AuditService interface {
	LogRequest(ctx context.Context, data *AuditData) error
}

type auditService struct {
	repo AuditRepository
}

func NewAuditService(repo AuditRepository) AuditService {
	return &auditService{repo: repo}
}

type AuditData struct {
	Method          string
	Path            string
	PathParams      map[string]string
	StatusCode      int
	RequestBody     []byte
	ResponseBody    []byte
	UserID          *int64
	AccountID       *int64
	IPAddress       string
	UserAgent       string
	ErrorMessage    string
	ExecutionTimeMs int
}

func (s *auditService) LogRequest(ctx context.Context, data *AuditData) error {
	action := extractAction(data.Path)

	auditLog := &AuditLog{
		UserID:          data.UserID,
		AccountID:       data.AccountID,
		Action:          action,
		Resource:        data.Path,
		Method:          data.Method,
		StatusCode:      &data.StatusCode,
		IPAddress:       data.IPAddress,
		UserAgent:       data.UserAgent,
		ErrorMessage:    data.ErrorMessage,
		ExecutionTimeMs: data.ExecutionTimeMs,
	}

	if len(data.RequestBody) > 0 {
		if json.Valid(data.RequestBody) {
			auditLog.RequestBody = json.RawMessage(data.RequestBody)
		} else {
			auditLog.RequestBody = json.RawMessage([]byte(`"` + string(data.RequestBody) + `"`))
		}
	}

	if len(data.ResponseBody) > 0 {
		responseData := data.ResponseBody
		if len(responseData) > 1000 {
			responseData = responseData[:1000]
		}

		if json.Valid(responseData) {
			auditLog.ResponseBody = json.RawMessage(responseData)
		} else {
			auditLog.ResponseBody = json.RawMessage([]byte(`"` + string(responseData) + `"`))
		}
	}

	if len(data.PathParams) > 0 {
		pathParamsJSON, err := json.Marshal(data.PathParams)
		if err != nil {
			log.Error().Err(err).Msg("failed to marshal path params")
		} else if len(pathParamsJSON) > 0 {
			auditLog.PathParams = json.RawMessage(pathParamsJSON)
		}
	}

	if err := s.repo.Create(ctx, auditLog); err != nil {
		log.Error().Err(err).Msg("failed to save audit log")
		return err
	}

	return nil
}

func extractAction(path string) string {
	if len(path) > 8 && path[:8] == "/api/v1/" {
		path = path[8:]
	}

	if len(path) > 0 && path[0] == '/' {
		path = path[1:]
	}

	for i, char := range path {
		if char == '/' {
			return path[:i]
		}
	}

	return path
}

func ReadBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}

	r.Body = io.NopCloser(io.Reader(r.Body))

	return body, nil
}

func ExtractUserInfo(r *http.Request) (*int64, *int64) {
	payload, ok := r.Context().Value("user").(*pkgJWT.EncryptedPayload)
	if !ok {
		return nil, nil
	}

	return &payload.UserID, &payload.AccountID
}

func GetIPAddress(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}

	return r.RemoteAddr
}

func MeasureExecutionTime(start time.Time) int {
	return int(time.Since(start).Milliseconds())
}
