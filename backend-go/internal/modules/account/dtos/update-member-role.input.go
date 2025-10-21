package dtos

import (
	"github.com/go-playground/validator/v10"
)

type UpdateMemberRoleInput struct {
	Role string `json:"role" binding:"required" validate:"required,oneof=owner admin member viewer"`
}

func (i *UpdateMemberRoleInput) Validate() error {
	v := validator.New()
	return v.Struct(i)
}
