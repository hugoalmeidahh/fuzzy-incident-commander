package dtos

import "strings"

type UpdateUserInput struct {
	Name     *string `json:"name,omitempty" validate:"omitempty,max=100"`
	IsActive *bool   `json:"is_active,omitempty"`
}

func (i *UpdateUserInput) Sanitize() {
	if i.Name != nil {
		name := strings.TrimSpace(*i.Name)
		i.Name = &name
	}
}
