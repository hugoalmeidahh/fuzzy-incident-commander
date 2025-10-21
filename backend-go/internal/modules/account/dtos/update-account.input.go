package dtos

import "strings"

type UpdateAccountInput struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,max=100"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=500"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

func (i *UpdateAccountInput) Sanitize() {
	if i.Name != nil {
		name := strings.TrimSpace(*i.Name)
		i.Name = &name
	}
	if i.Description != nil {
		desc := strings.TrimSpace(*i.Description)
		i.Description = &desc
	}
}
