package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type AuditRepository interface {
	Create(ctx context.Context, log *AuditLog) error
}

type auditRepository struct {
	db *sqlx.DB
}

func NewAuditRepository(db *sqlx.DB) AuditRepository {
	return &auditRepository{db: db}
}

func (r *auditRepository) Create(ctx context.Context, auditLog *AuditLog) error {
	query := `
		INSERT INTO audit_logs (
			user_id, account_id, action, resource, method, status_code,
			request_body, response_body, path_params, ip_address, user_agent,
			error_message, execution_time_ms, created_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW()
		)
	`

	var requestBody interface{} = nil
	if len(auditLog.RequestBody) > 0 {
		requestBody = auditLog.RequestBody
	}

	var responseBody interface{} = nil
	if len(auditLog.ResponseBody) > 0 {
		responseBody = auditLog.ResponseBody
	}

	var pathParams interface{} = nil
	if len(auditLog.PathParams) > 0 {
		pathParams = auditLog.PathParams
	}

	_, err := r.db.ExecContext(ctx, query,
		auditLog.UserID,
		auditLog.AccountID,
		auditLog.Action,
		auditLog.Resource,
		auditLog.Method,
		auditLog.StatusCode,
		requestBody,
		responseBody,
		pathParams,
		auditLog.IPAddress,
		auditLog.UserAgent,
		auditLog.ErrorMessage,
		auditLog.ExecutionTimeMs,
	)

	if err != nil {
		log.Error().Err(err).Msg("failed to create audit log")
		return err
	}

	return nil
}

type AuditLog struct {
	ID              int64           `db:"id"`
	UserID          *int64          `db:"user_id"`
	AccountID       *int64          `db:"account_id"`
	Action          string          `db:"action"`
	Resource        string          `db:"resource"`
	Method          string          `db:"method"`
	StatusCode      *int            `db:"status_code"`
	RequestBody     json.RawMessage `db:"request_body"`
	ResponseBody    json.RawMessage `db:"response_body"`
	PathParams      json.RawMessage `db:"path_params"`
	IPAddress       string          `db:"ip_address"`
	UserAgent       string          `db:"user_agent"`
	ErrorMessage    string          `db:"error_message"`
	ExecutionTimeMs int             `db:"execution_time_ms"`
	CreatedAt       time.Time       `db:"created_at"`
}
