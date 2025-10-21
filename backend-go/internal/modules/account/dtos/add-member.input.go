package dtos

import (
	"github.com/go-playground/validator/v10"
)

type AddMemberInput struct {
	UserID int64  `json:"user_id" binding:"required" validate:"required"`
	Role   string `json:"role" binding:"required" validate:"required,oneof=owner admin member viewer"`
}

func (i *AddMemberInput) Validate() error {
	v := validator.New()
	return v.Struct(i)
}
