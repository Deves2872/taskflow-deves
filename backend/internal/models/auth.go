package models

type RegisterRequest struct {
	Name     string `json:"name" example:"John Doe" binding:"required"`
	Email    string `json:"email" example:"john@example.com" binding:"required"`
	Password string `json:"password" example:"password123" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" example:"john@example.com" binding:"required"`
	Password string `json:"password" example:"password123" binding:"required"`
}
