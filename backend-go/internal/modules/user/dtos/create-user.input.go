package dtos

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

type CreateUserInput struct {
	Email    string `json:"email" binding:"required,email" validate:"required,email"`
	Password string `json:"password" binding:"required,min=8" validate:"required,min=8"`
	Name     string `json:"name" binding:"required" validate:"required,max=100"`
}

func (i *CreateUserInput) Validate() error {
	v := validator.New()
	return v.Struct(i)
}

func (i *CreateUserInput) Sanitize() {
	i.Email = strings.ToLower(strings.TrimSpace(i.Email))
	i.Name = strings.TrimSpace(i.Name)
}
