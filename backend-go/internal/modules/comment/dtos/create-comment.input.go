package dtos

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

type CreateCommentInput struct {
	Content string `json:"content" validate:"required,min=1,max=5000" example:"Este é um comentário sobre o incidente"`
}

func (i *CreateCommentInput) Validate() error {
	v := validator.New()
	v.RegisterValidation("safe_string", validateSafeString)
	return v.Struct(i)
}

func (i *CreateCommentInput) Sanitize() {
	i.Content = strings.TrimSpace(i.Content)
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
