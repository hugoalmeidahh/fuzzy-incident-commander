package dtos

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

type UpdateIncidentInput struct {
	Title       *string `json:"title,omitempty" validate:"omitempty,min=3,max=255"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=5000"`
	Status      *string `json:"status,omitempty" validate:"omitempty,oneof=open in_progress resolved cancelled"`
	Priority    *string `json:"priority,omitempty" validate:"omitempty,oneof=low medium high critical"`
	AssignedTo  *int64  `json:"assigned_to,omitempty"`
}

func (i *UpdateIncidentInput) Validate() error {
	v := validator.New()
	return v.Struct(i)
}

func (i *UpdateIncidentInput) Sanitize() {
	if i.Title != nil {
		*i.Title = strings.TrimSpace(*i.Title)
	}
	if i.Description != nil {
		*i.Description = strings.TrimSpace(*i.Description)
	}
}
