package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"taskflow/internal/middleware"
	"taskflow/internal/models"
	"taskflow/internal/repository"
	"taskflow/internal/service"
	"taskflow/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(service *service.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

func parseDate(dateStr *string) *time.Time {
	if dateStr == nil {
		return nil
	}

	t, err := time.Parse("2006-01-02", *dateStr)
	if err != nil {
		return nil // or panic/log
	}

	return &t
}

// @Summary Create Task for project
// @Tags Project
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param body body models.CreateTask true "Create task"
// @Success 201 {object} models.CreateTaskResponse
// @Router /projects/{id}/tasks [post]
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Title       string              `json:"title"`
		Description *string             `json:"description,omitempty"`
		AssigneeID  string              `json:"assignee_id,omitempty"`
		DueDate     string              `json:"due_date"`
		Status      models.TaskStatus   `json:"status,omitempty"`
		Priority    models.TaskPriority `json:"priority,omitempty"`
	}

	json.NewDecoder(r.Body).Decode(&req)
	userID := middleware.GetUserID(r)

	Task := repository.Task{
		Title:       req.Title,
		Description: req.Description,
		ProjectID:   uuid.MustParse(id),
		AssigneeID:  uuid.MustParse(req.AssigneeID),
		DueDate:     *parseDate(&req.DueDate),
		Status:      req.Status,
		Priority:    req.Priority,
	}

	task, err := h.service.Create(r.Context(), userID, Task)
	if err != nil {
		utils.Error(w, 500, err.Error(), nil)
		return
	}
	utils.Success(w, http.StatusOK, task, "Success")
}

// @Summary Get Tasks by id
// @Tags Tasks
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Success 201 {object} repository.Task
// @Router /tasks/{id} [get]
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	task, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		utils.Error(w, 500, err.Error(), nil)
		return
	}

	utils.Success(w, http.StatusOK, task, "Success")
}

// @Summary Get project Tasks
// @Tags Project
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param assignee_id query string false "Assignee ID"
// @Param status query models.TaskStatus false "Status"
// @Param sort_by query models.TaskSortBy false "Sort by"
// @Success 201 {object} []repository.Task
// @Router /projects/{id}/tasks [get]
func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	status := r.URL.Query().Get("status")
	assignee_id := r.URL.Query().Get("assignee_id")
	sort_by := r.URL.Query().Get("sort_by")

	userID := middleware.GetUserID(r)

	task, err := h.service.GetTasks(r.Context(), userID, assignee_id, id, models.TaskStatus(status), models.TaskSortBy(sort_by))
	if err != nil {
		utils.Error(w, 500, err.Error(), nil)
		return
	}

	utils.Success(w, http.StatusOK, task, "Success")
}

// @Summary Update Task
// @Tags Tasks
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Task ID"
// @Param body body models.UpdateTask true "Update Task"
// @Success 201 {object} []repository.Task
// @Router /tasks/{id} [put]
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	var req struct {
		Title       string              `json:"title,omitempty"`
		Description string              `json:"description,omitempty"`
		DueDate     time.Time           `json:"due_date,omitempty"`
		AssigneeID  *uuid.UUID          `json:"assignee_id,omitempty"`
		Status      models.TaskStatus   `json:"status,omitempty"`
		Priority    models.TaskPriority `json:"priority,omitempty"`
	}

	json.NewDecoder(r.Body).Decode(&req)
	t := repository.Task{
		Title:       req.Title,
		Description: &req.Description,
		DueDate:     req.DueDate,
		AssigneeID:  *req.AssigneeID,
		Status:      req.Status,
		Priority:    req.Priority,
	}
	project, err := h.service.Update(r.Context(), id, userID, t)
	if err != nil {
		utils.Error(w, 500, err.Error(), nil)
		return
	}

	utils.Success(w, http.StatusOK, project, "Success")
}

// @Summary Delete Task
// @Tags Tasks
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Task ID"
// @Success 201 {object} []repository.Task
// @Router /tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	err := h.service.Delete(r.Context(), id, userID)
	if err != nil {
		if err == models.ErrForbidden {
			utils.Error(w, 403, "Unauthorised Action!!", nil)
		}
		if err == models.ErrNotFound {
			utils.Error(w, 404, "not found!!", nil)
		}
		utils.Error(w, 500, err.Error(), nil)
		return
	}

	utils.Success(w, http.StatusOK, nil, "Project Deleted!!")
}
