package dtos

import "strings"

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (i *LoginInput) Sanitize() {
	i.Email = strings.ToLower(strings.TrimSpace(i.Email))
}
