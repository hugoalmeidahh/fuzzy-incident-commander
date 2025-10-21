package user

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type UserRepository interface {
	Create(ctx context.Context, user *User) (*User, error)
	FindByID(ctx context.Context, id int64) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindAll(ctx context.Context, page, perPage int, search string) ([]*User, int64, error)
	Update(ctx context.Context, user *User) (*User, error)
	Delete(ctx context.Context, id int64) error
	UpdateLastLogin(ctx context.Context, id int64) error
}

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) Create(ctx context.Context, user *User) (*User, error) {
	query := `
		INSERT INTO users (email, password_hash, name, is_active, email_verified, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
		user.Name,
		user.IsActive,
		user.EmailVerified,
	).Scan(&user.ID, &user.CreatedAt)

	if err != nil {
		log.Error().Err(err).Msg("failed to create user")
		return nil, err
	}

	return user, nil
}

func (r *userRepository) FindByID(ctx context.Context, id int64) (*User, error) {
	query := `
		SELECT id, email, password_hash, name, is_active, email_verified, 
		       last_login_at, created_at, updated_at, deleted_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`

	var user User
	err := r.db.GetContext(ctx, &user, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Error().Err(err).Int64("id", id).Msg("failed to find user by id")
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	query := `
		SELECT id, email, password_hash, name, is_active, email_verified, 
		       last_login_at, created_at, updated_at, deleted_at
		FROM users
		WHERE email = $1 AND deleted_at IS NULL
	`

	var user User
	err := r.db.GetContext(ctx, &user, query, email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Error().Err(err).Str("email", email).Msg("failed to find user by email")
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) FindAll(ctx context.Context, page, perPage int, search string) ([]*User, int64, error) {
	offset := (page - 1) * perPage

	query := `
		SELECT id, email, password_hash, name, is_active, email_verified, 
		       last_login_at, created_at, updated_at, deleted_at
		FROM users
		WHERE deleted_at IS NULL
		AND ($1 = '' OR name ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%')
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	var users []*User
	err := r.db.SelectContext(ctx, &users, query, search, perPage, offset)
	if err != nil {
		log.Error().Err(err).Msg("failed to find all users")
		return nil, 0, err
	}

	countQuery := `
		SELECT COUNT(*) 
		FROM users 
		WHERE deleted_at IS NULL
		AND ($1 = '' OR name ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%')
	`

	var total int64
	err = r.db.GetContext(ctx, &total, countQuery, search)
	if err != nil {
		log.Error().Err(err).Msg("failed to count users")
		return nil, 0, err
	}

	return users, total, nil
}

func (r *userRepository) Update(ctx context.Context, user *User) (*User, error) {
	now := time.Now()
	user.UpdatedAt = &now

	query := `
		UPDATE users
		SET name = $1, is_active = $2, email_verified = $3, updated_at = $4
		WHERE id = $5 AND deleted_at IS NULL
		RETURNING updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		user.Name,
		user.IsActive,
		user.EmailVerified,
		user.UpdatedAt,
		user.ID,
	).Scan(&user.UpdatedAt)

	if err != nil {
		log.Error().Err(err).Int64("id", user.ID).Msg("failed to update user")
		return nil, err
	}

	return user, nil
}

func (r *userRepository) Delete(ctx context.Context, id int64) error {
	now := time.Now()

	query := `
		UPDATE users
		SET deleted_at = $1
		WHERE id = $2 AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, now, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to delete user")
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

func (r *userRepository) UpdateLastLogin(ctx context.Context, id int64) error {
	now := time.Now()

	query := `
		UPDATE users
		SET last_login_at = $1
		WHERE id = $2 AND deleted_at IS NULL
	`

	_, err := r.db.ExecContext(ctx, query, now, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to update last login")
		return err
	}

	return nil
}
