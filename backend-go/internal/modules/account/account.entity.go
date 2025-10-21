package account

import (
	"time"

	"incident-commander/internal/modules/account/dtos"
)

type Account struct {
	ID          int64      `json:"id" db:"id"`
	Name        string     `json:"name" db:"name"`
	Slug        *string    `json:"slug,omitempty" db:"slug"`
	Description *string    `json:"description,omitempty" db:"description"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	OwnerID     int64      `json:"owner_id" db:"owner_id"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

type AccountMember struct {
	ID        int64      `json:"id" db:"id"`
	AccountID int64      `json:"account_id" db:"account_id"`
	UserID    int64      `json:"user_id" db:"user_id"`
	Role      string     `json:"role" db:"role"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

func (a *Account) ToOutput() *dtos.AccountOutput {
	slug := ""
	if a.Slug != nil {
		slug = *a.Slug
	}

	description := ""
	if a.Description != nil {
		description = *a.Description
	}

	descPtr := &description

	return &dtos.AccountOutput{
		ID:          a.ID,
		Name:        a.Name,
		Slug:        slug,
		Description: descPtr,
		IsActive:    a.IsActive,
		OwnerID:     a.OwnerID,
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}
}
