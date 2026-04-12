package models

import (
	"time"

	"github.com/google/uuid"
)

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

type TaskPriority string

const (
	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
)

type TaskSortBy string

const (
	DueDate  TaskSortBy = "due_date"
	Priority TaskSortBy = "priority"
)

type CreateTask struct {
	Title       string       `json:"title"`
	Description *string      `json:"description"`
	DueDate     time.Time    `json:"due_date"`
	AssigneeID  uuid.UUID    `json:"assignee_id,omitempty"`
	Status      TaskStatus   `json:"status,omitempty"`
	Priority    TaskPriority `json:"priority"`
}

type UpdateTask struct {
	Title       string       `json:"title,omitempty"`
	Description string       `json:"description,omitempty"`
	DueDate     time.Time    `json:"due_date,omitempty"`
	AssigneeID  *uuid.UUID   `json:"assignee_id,omitempty"`
	Status      TaskStatus   `json:"status,omitempty"`
	Priority    TaskPriority `json:"priority,omitempty"`
}

type GetTasksFilters struct {
	Status     TaskStatus `json:"status,omitempty"`
	ProjectID  string     `json:"project_id,omitempty"`
	AssigneeID string     `json:"assignee_id,omitempty"`
	SortBy     TaskSortBy `json:"sort_by,omitempty"`
}
