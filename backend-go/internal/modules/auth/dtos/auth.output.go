package dtos

type AuthOutput struct {
	Token     string      `json:"token"`
	Type      string      `json:"type"`
	ExpiresIn int         `json:"expires_in"`
	User      *UserOutput `json:"user"`
}

type UserOutput struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}
