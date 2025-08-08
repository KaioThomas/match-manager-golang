package utils

import "strings"

type Paginated struct {
	Content []any
	TotalSize int `json:"totalSize"`
	Page int      `json:"page"`
}

type Pagination struct {
	Page int    `json:"page"`
	Size int    `json:"size"`
	Sort string `json:"sort"`
}

func (p *Pagination) DefineDefaultValuesIfEmpty() {

	p.Sort = strings.ToUpper(p.Sort)

	if IsEmpty(p.Sort) || (p.Sort != "ASC" && p.Sort != "DESC") {
		p.Sort = "ASC"
	}

	if p.Size == 0 {
		p.Size = 20
	}

	if p.Page == 0 {
		p.Page = 1
	}
}