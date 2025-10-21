package dtos

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

type CreateAccountInput struct {
	Name        string  `json:"name" binding:"required" validate:"required,max=100"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=500"`
}

func (i *CreateAccountInput) Validate() error {
	v := validator.New()
	return v.Struct(i)
}

func (i *CreateAccountInput) Sanitize() {
	i.Name = strings.TrimSpace(i.Name)
	if i.Description != nil {
		desc := strings.TrimSpace(*i.Description)
		i.Description = &desc
	}
}
