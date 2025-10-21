package dtos

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

type UpdateCommentInput struct {
	Content string `json:"content" binding:"required" validate:"required,min=1,max=5000" example:"Comentário atualizado"`
}

func (i *UpdateCommentInput) Validate() error {
	v := validator.New()
	return v.Struct(i)
}

func (i *UpdateCommentInput) Sanitize() {
	i.Content = strings.TrimSpace(i.Content)
}
