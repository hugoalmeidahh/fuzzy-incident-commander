package dtos

import "time"

type CommentOutput struct {
	ID         int64      `json:"id" example:"1"`
	IncidentID int64      `json:"incident_id" example:"1"`
	UserID     int64      `json:"user_id" example:"2"`
	Content    string     `json:"content" example:"Este é um comentário sobre o incidente"`
	CreatedAt  time.Time  `json:"created_at" example:"2025-10-20T01:20:35.129918Z"`
	UpdatedAt  *time.Time `json:"updated_at,omitempty" example:"2025-10-20T01:30:16.671851Z"`
}

type CommentWithUserOutput struct {
	ID         int64      `db:"id" json:"id" example:"1"`
	IncidentID int64      `db:"incident_id" json:"incident_id" example:"1"`
	UserID     int64      `db:"user_id" json:"user_id" example:"2"`
	UserName   string     `db:"user_name" json:"user_name" example:"João"`
	UserEmail  string     `db:"user_email" json:"user_email" example:"joao@example.com"`
	Content    string     `db:"content" json:"content" example:"Este é um comentário sobre o incidente"`
	CreatedAt  time.Time  `db:"created_at" json:"created_at" example:"2025-10-20T01:20:35.129918Z"`
	UpdatedAt  *time.Time `db:"updated_at" json:"updated_at,omitempty" example:"2025-10-20T01:30:16.671851Z"`
}

type PaginatedCommentsOutput struct {
	Comments   []CommentWithUserOutput `json:"comments"`
	Total      int64                   `json:"total" example:"10"`
	Page       int                     `json:"page" example:"1"`
	PerPage    int                     `json:"per_page" example:"10"`
	TotalPages int                     `json:"total_pages" example:"1"`
}
