package dtos

type GetAllCommentsInput struct {
	Page    int    `json:"page" query:"page" validate:"min=1"`
	PerPage int    `json:"per_page" query:"per_page" validate:"min=1,max=100"`
	Search  string `json:"search" query:"search"`
}

func (i *GetAllCommentsInput) GetDefaultValues() {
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

