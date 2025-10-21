package dtos

import "time"

type GetAllIncidentsInput struct {
	Page       int       `json:"page" query:"page" validate:"min=1"`
	PerPage    int       `json:"per_page" query:"per_page" validate:"min=1,max=100"`
	Status     string    `json:"status" query:"status"`
	Priority   string    `json:"priority" query:"priority"`
	StartDate  *time.Time `json:"start_date" query:"start_date"`
	EndDate    *time.Time `json:"end_date" query:"end_date"`
	Search     string    `json:"search" query:"search"`
}

func (i *GetAllIncidentsInput) GetDefaultValues() {
	if i.Page <= 0 {
		i.Page = 1
	}
	if i.PerPage <= 0 {
		i.PerPage = 10
	}
	if i.PerPage > 100 {
		i.PerPage = 100
	}
}

