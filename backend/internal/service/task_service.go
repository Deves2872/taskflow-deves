package service

import (
	"context"
	"errors"
	"taskflow/internal/models"
	"taskflow/internal/repository"

	"github.com/google/uuid"
)

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(repo *repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) Create(ctx context.Context, userID string, t repository.Task) (repository.Task, error) {
	owner_id, err := uuid.Parse(userID)
	if err != nil {
		return repository.Task{}, err
	}
	task := repository.Task{
		ID:          uuid.New(),
		Title:       t.Title,
		Description: t.Description,
		OwnerID:     owner_id,
		AssigneeID:  t.AssigneeID,
		ProjectID:   t.ProjectID,
		DueDate:     t.DueDate,
		Status:      t.Status,
	}

	err = s.repo.Create(ctx, task)

	return task, err
}

func (s *TaskService) GetTasks(ctx context.Context, userID string, assigneeId string,
	projectID string, status models.TaskStatus, sort_by models.TaskSortBy) ([]repository.Task, error) {
	return s.repo.GetTasks(ctx, assigneeId, projectID, userID, status, sort_by)
}

func (s *TaskService) GetByID(ctx context.Context, taskID string) ([]repository.Task, error) {
	if !isValidUUID(taskID) {
		return nil, errors.ErrUnsupported
	}
	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		if err == models.ErrNotFound {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	return []repository.Task{*task}, nil
}

func (s *TaskService) Update(ctx context.Context, taskID, userID string, t repository.Task) ([]repository.Task, error) {
	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		if err == models.ErrNotFound {
			return nil, models.ErrNotFound
		}
		if task.OwnerID.String() != userID || task.OwnerID.String() != task.ProjectOwnerId.String() {
			return nil, models.ErrForbidden
		}
	}

	// 🔥 Create updated copy
	updatedTask := *task // copy struct

	// Apply changes
	if t.Title != "" && t.Title != task.Title {
		updatedTask.Title = t.Title
	}

	if t.Description != nil {
		if task.Description == nil || t.Description != task.Description {
			updatedTask.Description = t.Description
		}
	}

	// 🔥 No changes
	if updatedTask.Title == task.Title &&
		((updatedTask.Description == nil && task.Description == nil) ||
			(updatedTask.Description != nil && task.Description != nil && *updatedTask.Description == *task.Description)) {
		return []repository.Task{*task}, nil
	}

	// 🔥 Update DB
	err = s.repo.UpdatePartial(ctx, taskID, updatedTask)
	if err != nil {
		return nil, err
	}

	return []repository.Task{updatedTask}, nil
}

func (s *TaskService) Delete(ctx context.Context, taskID, userID string) error {
	project, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		if project.OwnerID.String() != userID || project.ProjectOwnerId.String() != userID {
			return models.ErrForbidden
		}
		if err == models.ErrNotFound {
			return models.ErrNotFound
		}
		return err
	}

	return s.repo.Delete(ctx, taskID)
}
