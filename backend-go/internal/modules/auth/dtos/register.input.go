package dtos

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

type RegisterInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=100,strong_password"`
	Name     string `json:"name" validate:"required,min=3,max=100,safe_string"`
}

func (i *RegisterInput) Validate() error {
	v := validator.New()
	v.RegisterValidation("strong_password", validateStrongPassword)
	v.RegisterValidation("safe_string", validateSafeString)
	return v.Struct(i)
}

func (i *RegisterInput) Sanitize() {
	i.Email = strings.ToLower(strings.TrimSpace(i.Email))
	i.Name = strings.TrimSpace(i.Name)
}

func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	if len(password) < 8 {
		return false
	}

	if len(password) > 100 {
		return false
	}

	return true
}

func validateSafeString(fl validator.FieldLevel) bool {
	value := fl.Field().String()

	dangerousChars := []string{
		"<script", "</script>", "javascript:", "onerror=", "onload=",
		"onclick=", "onmouseover=", "onfocus=", "onblur=",
		"<iframe", "</iframe>", "<object", "</object>",
	}

	for _, char := range dangerousChars {
		if strings.Contains(strings.ToLower(value), char) {
			return false
		}
	}

	return true
}
