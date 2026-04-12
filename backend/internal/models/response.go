package models

import "errors"

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

type ErrorBody struct {
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

var (
	ErrForbidden = errors.New("forbidden")
	ErrNotFound  = errors.New("not found")
)
