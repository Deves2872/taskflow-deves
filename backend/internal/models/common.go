package models

type RegisterResponse struct {
	Message string `json:"message" example:"user created"`
}

type LoginResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

type LoginErrorResponse struct {
	Success bool   `json:"success" example:"false"`
	Message string `json:"message" example:"invalid credentials"`
	Error   struct {
		Message string `json:"message" example:"invalid credentials"`
	}
}

type CreateProjectResponse struct {
	Message string `json:"message" example:"project created"`
}

type CreateTaskResponse struct {
	Message string `json:"message" example:"task created"`
}
