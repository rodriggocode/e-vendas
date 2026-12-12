package categories

import "time"

type Category struct {
	ID               string    `json:"id"`
	ParentCategoryID *string   `json:"parent_category_id"`
	Name             string    `json:"name"`
	Slug             string    `json:"slug"`
	Active           bool      `json:"active"`
	SortOrder        int       `json:"sort_order"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
