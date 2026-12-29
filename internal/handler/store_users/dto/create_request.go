package dto

type CreateStoreUserRequest struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	Role   string `json:"role"` // "staff" ou "seller"
}
