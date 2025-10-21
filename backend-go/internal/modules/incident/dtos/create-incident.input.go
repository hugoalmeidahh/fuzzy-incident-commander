package dtos

import (
	"strings"

	"incident-commander/pkg/constants"

	"github.com/go-playground/validator/v10"
)

type CreateIncidentInput struct {
	Title       string `json:"title" validate:"required,min=3,max=255,safe_string"`
	Description string `json:"description" validate:"max=5000"`
	Priority    string `json:"priority" validate:"priority"`
	AssignedTo  *int64 `json:"assigned_to,omitempty"`
}

func (i *CreateIncidentInput) Validate() error {
	v := validator.New()
	v.RegisterValidation("priority", validatePriority)
	v.RegisterValidation("safe_string", validateSafeString)
	return v.Struct(i)
}

func (i *CreateIncidentInput) Sanitize() {
	i.Title = strings.TrimSpace(i.Title)
	i.Description = strings.TrimSpace(i.Description)

	i.Priority = strings.ToLower(strings.TrimSpace(i.Priority))

	if i.Priority == "" {
		i.Priority = constants.DefaultPriority
	}
}

func validatePriority(fl validator.FieldLevel) bool {
	priority := fl.Field().String()

	for _, p := range constants.ValidPriorities {
		if priority == p {
			return true
		}
	}

	return false
}

func validateSafeString(fl validator.FieldLevel) bool {
	value := fl.Field().String()

	for _, char := range constants.DangerousChars {
		if strings.Contains(strings.ToLower(value), char) {
			return false
		}
	}

	return true
}
