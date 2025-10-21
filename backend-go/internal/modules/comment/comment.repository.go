package comment

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/comment/dtos"
)

type CommentRepository interface {
	Create(ctx context.Context, comment *Comment) (*Comment, error)
	FindByID(ctx context.Context, id int64) (*Comment, error)
	FindByIncidentID(ctx context.Context, incidentID int64, page, perPage int) ([]*Comment, int64, error)
	Update(ctx context.Context, comment *Comment) (*Comment, error)
	Delete(ctx context.Context, id int64) error
	FindByIncidentIDWithUsers(ctx context.Context, incidentID int64, page, perPage int) ([]dtos.CommentWithUserOutput, int64, error)
}

type commentRepository struct {
	db *sqlx.DB
}

func NewCommentRepository(db *sqlx.DB) CommentRepository {
	return &commentRepository{db: db}
}

func (r *commentRepository) Create(ctx context.Context, comment *Comment) (*Comment, error) {
	query := `
		INSERT INTO incident_comments (incident_id, user_id, content, created_at)
		VALUES ($1, $2, $3, NOW())
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(ctx, query,
		comment.IncidentID,
		comment.UserID,
		comment.Content,
	).Scan(&comment.ID, &comment.CreatedAt)

	if err != nil {
		log.Error().Err(err).Msg("failed to create comment")
		return nil, err
	}

	return comment, nil
}

func (r *commentRepository) FindByID(ctx context.Context, id int64) (*Comment, error) {
	query := `
		SELECT id, incident_id, user_id, content, created_at, updated_at, deleted_at
		FROM incident_comments
		WHERE id = $1 AND deleted_at IS NULL
	`

	var comment Comment
	err := r.db.GetContext(ctx, &comment, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Error().Err(err).Int64("id", id).Msg("failed to find comment by id")
		return nil, err
	}

	return &comment, nil
}

func (r *commentRepository) FindByIncidentID(ctx context.Context, incidentID int64, page, perPage int) ([]*Comment, int64, error) {
	offset := (page - 1) * perPage

	query := `
		SELECT id, incident_id, user_id, content, created_at, updated_at, deleted_at
		FROM incident_comments
		WHERE incident_id = $1 AND deleted_at IS NULL
		ORDER BY created_at ASC
		LIMIT $2 OFFSET $3
	`

	var comments []*Comment
	err := r.db.SelectContext(ctx, &comments, query, incidentID, perPage, offset)
	if err != nil {
		log.Error().Err(err).Int64("incident_id", incidentID).Msg("failed to find comments by incident_id")
		return nil, 0, err
	}

	countQuery := `
		SELECT COUNT(*)
		FROM incident_comments
		WHERE incident_id = $1 AND deleted_at IS NULL
	`

	var total int64
	err = r.db.GetContext(ctx, &total, countQuery, incidentID)
	if err != nil {
		log.Error().Err(err).Int64("incident_id", incidentID).Msg("failed to count comments")
		return nil, 0, err
	}

	return comments, total, nil
}

func (r *commentRepository) Update(ctx context.Context, comment *Comment) (*Comment, error) {
	query := `
		UPDATE incident_comments
		SET content = $1, updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
		RETURNING updated_at
	`

	err := r.db.QueryRowContext(ctx, query,
		comment.Content,
		comment.ID,
	).Scan(&comment.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Error().Err(err).Int64("id", comment.ID).Msg("failed to update comment")
		return nil, err
	}

	return comment, nil
}

func (r *commentRepository) Delete(ctx context.Context, id int64) error {
	query := `
		UPDATE incident_comments
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to delete comment")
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

func (r *commentRepository) FindByIncidentIDWithUsers(ctx context.Context, incidentID int64, page, perPage int) ([]dtos.CommentWithUserOutput, int64, error) {
	offset := (page - 1) * perPage

	query := `
		SELECT 
			c.id,
			c.incident_id,
			c.user_id,
			u.name as user_name,
			u.email as user_email,
			c.content,
			c.created_at,
			c.updated_at
		FROM incident_comments c
		INNER JOIN users u ON c.user_id = u.id
		WHERE c.incident_id = $1 AND c.deleted_at IS NULL
		ORDER BY c.created_at ASC
		LIMIT $2 OFFSET $3
	`

	var comments []dtos.CommentWithUserOutput
	err := r.db.SelectContext(ctx, &comments, query, incidentID, perPage, offset)
	if err != nil {
		log.Error().Err(err).Int64("incident_id", incidentID).Msg("failed to find comments with users by incident_id")
		return nil, 0, err
	}

	countQuery := `
		SELECT COUNT(*)
		FROM incident_comments
		WHERE incident_id = $1 AND deleted_at IS NULL
	`

	var total int64
	err = r.db.GetContext(ctx, &total, countQuery, incidentID)
	if err != nil {
		log.Error().Err(err).Int64("incident_id", incidentID).Msg("failed to count comments")
		return nil, 0, err
	}

	return comments, total, nil
}

type Comment struct {
	ID         int64      `db:"id"`
	IncidentID int64      `db:"incident_id"`
	UserID     int64      `db:"user_id"`
	Content    string     `db:"content"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  *time.Time `db:"updated_at"`
	DeletedAt  *time.Time `db:"deleted_at"`
}
