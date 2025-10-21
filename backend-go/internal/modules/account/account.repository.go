package account

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"

	"incident-commander/internal/modules/account/dtos"
)

type AccountRepository interface {
	Create(ctx context.Context, account *Account) (*Account, error)
	FindByID(ctx context.Context, id int64) (*Account, error)
	FindBySlug(ctx context.Context, slug string) (*Account, error)
	FindByUserID(ctx context.Context, userID int64, page, perPage int) ([]*Account, int64, error)
	Update(ctx context.Context, account *Account) (*Account, error)
	Delete(ctx context.Context, id int64) error
	CreateMember(ctx context.Context, member *AccountMember) (*AccountMember, error)
	FindMember(ctx context.Context, accountID, userID int64) (*AccountMember, error)
	UpdateMemberRole(ctx context.Context, accountID, userID int64, role string) (*AccountMember, error)
	DeleteMember(ctx context.Context, accountID, userID int64) error
	FindMembersWithUsers(ctx context.Context, accountID int64) ([]dtos.UserMemberOutput, error)
}

type accountRepository struct {
	db *sqlx.DB
}

func NewAccountRepository(db *sqlx.DB) AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) Create(ctx context.Context, account *Account) (*Account, error) {
	query := `
		INSERT INTO accounts (name, slug, description, is_active, owner_id, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(ctx, query, account.Name, account.Slug, account.Description, account.IsActive, account.OwnerID).
		Scan(&account.ID, &account.CreatedAt)

	if err != nil {
		log.Error().Err(err).Msg("failed to create account")
		return nil, err
	}

	return account, nil
}

func (r *accountRepository) FindByID(ctx context.Context, id int64) (*Account, error) {
	query := `
		SELECT id, name, slug, description, is_active, owner_id, created_at, updated_at, deleted_at
		FROM accounts
		WHERE id = $1 AND deleted_at IS NULL
	`

	var account Account
	err := r.db.GetContext(ctx, &account, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Error().Err(err).Int64("id", id).Msg("failed to find account by id")
		return nil, err
	}

	return &account, nil
}

func (r *accountRepository) FindBySlug(ctx context.Context, slug string) (*Account, error) {
	query := `
		SELECT id, name, slug, description, is_active, owner_id, created_at, updated_at, deleted_at
		FROM accounts
		WHERE slug = $1 AND deleted_at IS NULL
	`

	var account Account
	err := r.db.GetContext(ctx, &account, query, slug)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &account, nil
}

func (r *accountRepository) FindByUserID(ctx context.Context, userID int64, page, perPage int) ([]*Account, int64, error) {
	offset := (page - 1) * perPage

	query := `
		SELECT a.id, a.name, a.slug, a.description, a.is_active, a.owner_id, a.created_at, a.updated_at, a.deleted_at
		FROM accounts a
		WHERE a.deleted_at IS NULL
		  AND (a.owner_id = $1 OR EXISTS (
			SELECT 1 FROM account_members am 
			WHERE am.account_id = a.id 
			  AND am.user_id = $1 
			  AND am.deleted_at IS NULL
		  ))
		ORDER BY a.created_at DESC
		LIMIT $2 OFFSET $3
	`

	var accounts []*Account
	err := r.db.SelectContext(ctx, &accounts, query, userID, perPage, offset)
	if err != nil {
		log.Error().Err(err).Msg("failed to find accounts by user id")
		return nil, 0, err
	}

	countQuery := `
		SELECT COUNT(a.id)
		FROM accounts a
		WHERE a.deleted_at IS NULL
		  AND (a.owner_id = $1 OR EXISTS (
			SELECT 1 FROM account_members am 
			WHERE am.account_id = a.id 
			  AND am.user_id = $1 
			  AND am.deleted_at IS NULL
		  ))
	`

	var total int64
	err = r.db.GetContext(ctx, &total, countQuery, userID)
	if err != nil {
		log.Error().Err(err).Msg("failed to count accounts")
		return nil, 0, err
	}

	return accounts, total, nil
}

func (r *accountRepository) Update(ctx context.Context, account *Account) (*Account, error) {
	now := time.Now()
	account.UpdatedAt = &now

	query := `
		UPDATE accounts
		SET name = $1, description = $2, is_active = $3, updated_at = $4
		WHERE id = $5 AND deleted_at IS NULL
		RETURNING updated_at
	`

	err := r.db.QueryRowContext(ctx, query, account.Name, account.Description, account.IsActive, account.UpdatedAt, account.ID).
		Scan(&account.UpdatedAt)

	if err != nil {
		log.Error().Err(err).Int64("id", account.ID).Msg("failed to update account")
		return nil, err
	}

	return account, nil
}

func (r *accountRepository) Delete(ctx context.Context, id int64) error {
	now := time.Now()

	query := `
		UPDATE accounts
		SET deleted_at = $1
		WHERE id = $2 AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, now, id)
	if err != nil {
		log.Error().Err(err).Int64("id", id).Msg("failed to delete account")
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *accountRepository) CreateMember(ctx context.Context, member *AccountMember) (*AccountMember, error) {
	query := `
		INSERT INTO account_members (account_id, user_id, role, created_at)
		VALUES ($1, $2, $3, NOW())
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(ctx, query, member.AccountID, member.UserID, member.Role).
		Scan(&member.ID, &member.CreatedAt)

	if err != nil {
		log.Error().Err(err).Msg("failed to create account member")
		return nil, err
	}

	return member, nil
}

func (r *accountRepository) FindMember(ctx context.Context, accountID, userID int64) (*AccountMember, error) {
	query := `
		SELECT id, account_id, user_id, role, created_at, updated_at, deleted_at
		FROM account_members
		WHERE account_id = $1 AND user_id = $2 AND deleted_at IS NULL
	`

	var member AccountMember
	err := r.db.GetContext(ctx, &member, query, accountID, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &member, nil
}

func (r *accountRepository) UpdateMemberRole(ctx context.Context, accountID, userID int64, role string) (*AccountMember, error) {
	query := `
		UPDATE account_members
		SET role = $1, updated_at = NOW()
		WHERE account_id = $2 AND user_id = $3 AND deleted_at IS NULL
		RETURNING id, account_id, user_id, role, created_at, updated_at, deleted_at
	`

	var member AccountMember
	err := r.db.QueryRowContext(ctx, query, role, accountID, userID).Scan(
		&member.ID,
		&member.AccountID,
		&member.UserID,
		&member.Role,
		&member.CreatedAt,
		&member.UpdatedAt,
		&member.DeletedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		log.Error().Err(err).Msg("failed to update member role")
		return nil, err
	}

	return &member, nil
}

func (r *accountRepository) DeleteMember(ctx context.Context, accountID, userID int64) error {
	query := `
		UPDATE account_members
		SET deleted_at = NOW()
		WHERE account_id = $1 AND user_id = $2 AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, accountID, userID)
	if err != nil {
		log.Error().Err(err).Msg("failed to delete member")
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

func (r *accountRepository) FindMembersWithUsers(ctx context.Context, accountID int64) ([]dtos.UserMemberOutput, error) {
	query := `
		SELECT 
			am.id,
			am.account_id,
			am.user_id,
			am.role,
			u.name as user_name,
			u.email as user_email,
			am.created_at
		FROM account_members am
		INNER JOIN users u ON am.user_id = u.id
		WHERE am.account_id = $1 AND am.deleted_at IS NULL
		ORDER BY am.created_at ASC
	`

	var members []dtos.UserMemberOutput
	err := r.db.SelectContext(ctx, &members, query, accountID)
	if err != nil {
		log.Error().Err(err).Int64("account_id", accountID).Msg("failed to find members with users")
		return nil, err
	}

	return members, nil
}
