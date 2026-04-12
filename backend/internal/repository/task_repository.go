package repository

import (
	"context"
	"fmt"
	"time"

	"taskflow/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Task struct {
	ID             uuid.UUID           `json:"id"`
	Title          string              `json:"title"`
	Description    *string             `json:"description,omitempty"`
	Status         models.TaskStatus   `json:"status"`
	Priority       models.TaskPriority `json:"priority"`
	ProjectID      uuid.UUID           `json:"project_id"`
	AssigneeID     uuid.UUID           `json:"assignee_id,omitempty"`
	DueDate        time.Time           `json:"due_date,omitempty"`
	OwnerID        uuid.UUID           `json:"owner_id"`
	ProjectOwnerId uuid.UUID           `json:"project_owner_id,omitempty"`
}

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, t Task) error {
	query := `
		INSERT INTO tasks (id, title, description, status, project_id, assignee_id, owner_id, due_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(ctx, query,
		t.ID,
		t.Title,
		t.Description,
		t.Status,
		t.ProjectID,
		t.AssigneeID,
		t.OwnerID,
		t.DueDate,
	)

	return err
}

func (r *TaskRepository) GetTasks(
	ctx context.Context, assigneeID string, projectID string,
	ownerID string, status models.TaskStatus, sortBy models.TaskSortBy) ([]Task, error) {
	query := "SELECT id, title, description, assignee_id, status, priority, project_id, due_date FROM tasks WHERE "
	args := []interface{}{}
	argsPos := 1

	if assigneeID != "" {
		query += "assignee_id = $" + fmt.Sprint(argsPos)
		args = append(args, assigneeID)
		argsPos++
	}
	if projectID != "" {
		if len(args) > 0 {
			query += " AND "
		}
		query += "project_id = $" + fmt.Sprint(argsPos)
		args = append(args, projectID)
		argsPos++
	}
	if ownerID != "" {
		if len(args) > 0 {
			query += " AND "
		}
		query += "owner_id = $" + fmt.Sprint(argsPos)
		args = append(args, ownerID)
		argsPos++
	}
	if status != "" {
		if len(args) > 0 {
			query += " AND "
		}
		query += "status = $" + fmt.Sprint(argsPos)
		args = append(args, status)
		argsPos++
	}
	if sortBy != "" {
		query += " Order BY $" + fmt.Sprint(sortBy)
		args = append(args, sortBy)
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task

	for rows.Next() {
		var p Task
		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Description,
			&p.ProjectID,
			&p.AssigneeID,
			&p.OwnerID,
			&p.Status,
			&p.DueDate,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, p)
	}

	return tasks, nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id string) (*Task, error) {
	query := `
	SELECT 
	t.id,
	t.title,
	t.description,
	t.project_id,
	t.assignee_id,
	t.owner_id,
	t.status,
	t.due_date,

	p.owner_id AS project_owner_id

	FROM tasks t
	JOIN projects p ON t.project_id = p.id
	WHERE t.id = $1;
	`

	var p Task

	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID,
		&p.Title,
		&p.Description,
		&p.AssigneeID,
		&p.ProjectID,
		&p.OwnerID,
		&p.Status,
		&p.Priority,
		&p.ProjectOwnerId,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	return &p, nil
}

func (r *TaskRepository) UpdatePartial(ctx context.Context, id string, task Task) error {
	query := "UPDATE tasks SET "
	args := []interface{}{}
	argPos := 1

	if task.Title != "" {
		query += "title = $" + fmt.Sprint(argPos)
		args = append(args, task.Title)
		argPos++
	}

	if task.Description != nil {
		if len(args) > 0 {
			query += ", "
		}
		query += "description = $" + fmt.Sprint(argPos)
		args = append(args, task.Description)
		argPos++
	}

	if task.AssigneeID.String() != "" {
		if len(args) > 0 {
			query += ", "
		}
		query += "assignee_id = $" + fmt.Sprint(argPos)
		args = append(args, task.AssigneeID)
		argPos++
	}

	query += " WHERE id = $" + fmt.Sprint(argPos)
	args = append(args, id)

	_, err := r.db.Exec(ctx, query, args...)
	return err
}

func (r *TaskRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM tasks WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}
