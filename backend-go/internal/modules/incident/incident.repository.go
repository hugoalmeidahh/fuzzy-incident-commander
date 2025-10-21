package incident

import (
	"context"
	"database/sql"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/incident/dtos"
)

type IncidentRepository interface {
	Create(ctx context.Context, incident *Incident) (*Incident, error)
	FindByID(ctx context.Context, id int64) (*Incident, error)
	FindByAccountID(ctx context.Context, accountID int64, page, perPage int) ([]*Incident, int64, error)
	Update(ctx context.Context, incident *Incident) (*Incident, error)
	Delete(ctx context.Context, id int64) error
	FindByIDWithUsers(ctx context.Context, id int64) (*dtos.IncidentWithUsersOutput, error)
	FindByAccountIDWithUsers(ctx context.Context, accountID int64, page, perPage int) ([]dtos.IncidentWithUsersOutput, int64, error)
	FindByAccountIDWithUsersFiltered(ctx context.Context, accountID int64, page, perPage int, filters dtos.GetAllIncidentsInput) ([]dtos.IncidentWithUsersOutput, int64, error)
}

type incidentRepository struct {
	db *sqlx.DB
}

func NewIncidentRepository(db *sqlx.DB) IncidentRepository {
	return &incidentRepository{db: db}
}

func (r *incidentRepository) Create(ctx context.Context, incident *Incident) (*Incident, error) {
	query := `
		INSERT INTO incidents (account_id, title, description, status, priority, created_by, assigned_to, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(ctx, query,
		incident.AccountID,
		incident.Title,
		incident.Description,
		incident.Status,
		incident.Priority,
		incident.CreatedBy,
		incident.AssignedTo,
	).Scan(&incident.ID, &incident.CreatedAt)

	if err != nil {
		log.Error().Err(err).Msg("failed to create incident")
		return nil, err
	}

	return incident, nil
}

func (r *incidentRepository) FindByID(ctx context.Context, id int64) (*Incident, error) {
	query := `
		SELECT id, account_id, title, description, status, priority, created_by, assigned_to,
		       resolved_at, closed_at, created_at, updated_at, deleted_at
		FROM incidents
		WHERE id = $1 AND deleted_at IS NULL
	`

	var incident Incident
	err := r.db.GetContext(ctx, &incident, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Error().Err(err).Int64("id", id).Msg("failed to find incident by id")
		return nil, err
	}

	return &incident, nil
}

func (r *incidentRepository) FindByAccountID(ctx context.Context, accountID int64, page, perPage int) ([]*Incident, int64, error) {
	offset := (page - 1) * perPage

	query := `
		SELECT id, account_id, title, description, status, priority, created_by, assigned_to,
		       resolved_at, closed_at, created_at, updated_at, deleted_at
		FROM incidents
		WHERE account_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	var incidents []*Incident
	err := r.db.SelectContext(ctx, &incidents, query, accountID, perPage, offset)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to find incidents by account_id")
		return nil, 0, err
	}

	countQuery := `
		SELECT COUNT(*)
		FROM incidents
		WHERE account_id = $1 AND deleted_at IS NULL
	`

	var total int64
	err = r.db.GetContext(ctx, &total, countQuery, accountID)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to count incidents")
		return nil, 0, err
	}

	return incidents, total, nil
}

func (r *incidentRepository) Update(ctx context.Context, incident *Incident) (*Incident, error) {
	query := `
		UPDATE incidents
		SET title = $1, description = $2, status = $3, priority = $4, assigned_to = $5,
		    resolved_at = $6, closed_at = $7, updated_at = NOW()
		WHERE id = $8 AND deleted_at IS NULL
		RETURNING updated_at
	`

	err := r.db.QueryRowContext(ctx, query,
		incident.Title,
		incident.Description,
		incident.Status,
		incident.Priority,
		incident.AssignedTo,
		incident.ResolvedAt,
		incident.ClosedAt,
		incident.ID,
	).Scan(&incident.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Error().Err(err).Int64("id", incident.ID).Msg("failed to update incident")
		return nil, err
	}

	return incident, nil
}

func (r *incidentRepository) Delete(ctx context.Context, id int64) error {
	query := `
		UPDATE incidents
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to delete incident")
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *incidentRepository) FindByIDWithUsers(ctx context.Context, id int64) (*dtos.IncidentWithUsersOutput, error) {
	query := `
		SELECT 
			i.id,
			i.account_id,
			i.title,
			i.description,
			i.status,
			i.priority,
			i.created_by,
			u1.name as created_by_name,
			i.assigned_to,
			u2.name as assigned_to_name,
			i.resolved_at,
			i.closed_at,
			i.created_at,
			i.updated_at
		FROM incidents i
		LEFT JOIN users u1 ON i.created_by = u1.id
		LEFT JOIN users u2 ON i.assigned_to = u2.id
		WHERE i.id = $1 AND i.deleted_at IS NULL
	`

	var incident dtos.IncidentWithUsersOutput
	err := r.db.GetContext(ctx, &incident, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Error().Err(err).Int64("id", id).Msg("failed to find incident with users by id")
		return nil, err
	}

	return &incident, nil
}

func (r *incidentRepository) FindByAccountIDWithUsers(ctx context.Context, accountID int64, page, perPage int) ([]dtos.IncidentWithUsersOutput, int64, error) {
	offset := (page - 1) * perPage

	query := `
		SELECT 
			i.id,
			i.account_id,
			i.title,
			i.description,
			i.status,
			i.priority,
			i.created_by,
			u1.name as created_by_name,
			i.assigned_to,
			u2.name as assigned_to_name,
			i.resolved_at,
			i.closed_at,
			i.created_at,
			i.updated_at
		FROM incidents i
		LEFT JOIN users u1 ON i.created_by = u1.id
		LEFT JOIN users u2 ON i.assigned_to = u2.id
		WHERE i.account_id = $1 AND i.deleted_at IS NULL
		ORDER BY i.created_at DESC
		LIMIT $2 OFFSET $3
	`

	var incidents []dtos.IncidentWithUsersOutput
	err := r.db.SelectContext(ctx, &incidents, query, accountID, perPage, offset)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to find incidents with users by account_id")
		return nil, 0, err
	}

	countQuery := `
		SELECT COUNT(*)
		FROM incidents
		WHERE account_id = $1 AND deleted_at IS NULL
	`

	var total int64
	err = r.db.GetContext(ctx, &total, countQuery, accountID)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to count incidents")
		return nil, 0, err
	}

	return incidents, total, nil
}

func (r *incidentRepository) FindByAccountIDWithUsersFiltered(ctx context.Context, accountID int64, page, perPage int, filters dtos.GetAllIncidentsInput) ([]dtos.IncidentWithUsersOutput, int64, error) {
	offset := (page - 1) * perPage

	where := "i.account_id = $1 AND i.deleted_at IS NULL"
	args := []interface{}{accountID}
	argIdx := 2

	if filters.Status != "" {
		where += " AND i.status = $" + strconv.Itoa(argIdx)
		args = append(args, filters.Status)
		argIdx++
	}
	if filters.Priority != "" {
		where += " AND i.priority = $" + strconv.Itoa(argIdx)
		args = append(args, filters.Priority)
		argIdx++
	}
	if filters.Search != "" {
		where += " AND (i.title ILIKE '%' || $" + strconv.Itoa(argIdx) + " || '%' OR i.description ILIKE '%' || $" + strconv.Itoa(argIdx) + " || '%')"
		args = append(args, filters.Search)
		argIdx++
	}
	if filters.StartDate != nil {
		where += " AND i.created_at >= $" + strconv.Itoa(argIdx)
		args = append(args, *filters.StartDate)
		argIdx++
	}
	if filters.EndDate != nil {
		where += " AND i.created_at <= $" + strconv.Itoa(argIdx)
		args = append(args, *filters.EndDate)
		argIdx++
	}

	query := `
        SELECT 
            i.id,
            i.account_id,
            i.title,
            i.description,
            i.status,
            i.priority,
            i.created_by,
            u1.name as created_by_name,
            i.assigned_to,
            u2.name as assigned_to_name,
            i.resolved_at,
            i.closed_at,
            i.created_at,
            i.updated_at
        FROM incidents i
        LEFT JOIN users u1 ON i.created_by = u1.id
        LEFT JOIN users u2 ON i.assigned_to = u2.id
        WHERE ` + where + `
        ORDER BY i.created_at DESC
        LIMIT $` + strconv.Itoa(argIdx) + ` OFFSET $` + strconv.Itoa(argIdx+1) + `
    `

	var incidents []dtos.IncidentWithUsersOutput
	argsWithPage := append(args, perPage, offset)
	if err := r.db.SelectContext(ctx, &incidents, query, argsWithPage...); err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to find incidents with filters")
		return nil, 0, err
	}

	countQuery := `
        SELECT COUNT(*)
        FROM incidents i
        WHERE ` + where + `
    `
	var total int64
	if err := r.db.GetContext(ctx, &total, countQuery, args...); err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to count incidents with filters")
		return nil, 0, err
	}

	return incidents, total, nil
}

type Incident struct {
	ID          int64      `db:"id"`
	AccountID   int64      `db:"account_id"`
	Title       string     `db:"title"`
	Description string     `db:"description"`
	Status      string     `db:"status"`
	Priority    string     `db:"priority"`
	CreatedBy   int64      `db:"created_by"`
	AssignedTo  *int64     `db:"assigned_to"`
	ResolvedAt  *time.Time `db:"resolved_at"`
	ClosedAt    *time.Time `db:"closed_at"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at"`
}
