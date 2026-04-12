package models

type CreateProject struct {
	Name        string  `json:"name" example:"Project 1" binding:"required"`
	Description *string `json:"description" example:"test project description"`
}

type UpdateProject struct {
	Name        string  `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}
