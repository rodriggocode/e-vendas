package dto

type CreateCategoryRequest struct {
	Name             string  `json:"name"`
	ParentCategoryID *string `json:"parent_category_id"`
	SortOrder        int     `json:"sort_order"`
}

type UpdateCategoryRequest struct {
	Name             string  `json:"name"`
	ParentCategoryID *string `json:"parent_category_id"`
	SortOrder        int     `json:"sort_order"`
	Active           bool    `json:"active"`
}
