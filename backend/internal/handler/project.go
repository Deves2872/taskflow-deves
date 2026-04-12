package handler

import (
	"encoding/json"
	"net/http"

	"taskflow/internal/middleware"
	"taskflow/internal/models"
	"taskflow/internal/service"
	"taskflow/internal/utils"

	"github.com/go-chi/chi/v5"
)

type ProjectHandler struct {
	service *service.ProjectService
}

func NewProjectHandler(service *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{service: service}
}

// @Summary Create Project
// @Tags Project
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body models.CreateProject true "Create project"
// @Success 201 {object} models.CreateProjectResponse
// @Router /projects/ [post]
func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
	}

	json.NewDecoder(r.Body).Decode(&req)
	userID := middleware.GetUserID(r)
	project, err := h.service.Create(r.Context(), userID, req.Name, req.Description)
	if err != nil {
		if err == models.ErrForbidden {
			utils.Error(w, 403, err.Error(), nil)
			return
		}
		utils.Error(w, http.StatusNotFound, "not found", nil)
		return
	}
	utils.Success(w, http.StatusOK, project, "Success")
}

// @Summary Get Project by id
// @Tags Project
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Success 201 {object} repository.Project
// @Router /projects/{id} [get]
func (h *ProjectHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	project, err := h.service.GetByID(r.Context(), id, userID)
	if err != nil {
		if err == models.ErrForbidden {
			utils.Error(w, http.StatusForbidden, "forbidden", nil)
			return
		}
		utils.Error(w, http.StatusNotFound, "not found", nil)
		return
	}

	utils.Success(w, http.StatusOK, project, "Success")
}

// @Summary Get all Projects
// @Tags Project
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 201 {object} []repository.Project
// @Router /projects/ [get]
func (h *ProjectHandler) GetProjects(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	project, err := h.service.GetProjects(r.Context(), userID)
	if err != nil {
		utils.Error(w, 500, err.Error(), nil)
		return
	}

	utils.Success(w, http.StatusOK, project, "Success")
}

// @Summary Update Project
// @Tags Project
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Param body body models.UpdateProject true "Update project"
// @Success 201 {object} []repository.Project
// @Router /projects/{id} [put]
func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	var req struct {
		Name        string  `json:"name,omitempty"`
		Description *string `json:"description,omitempty"`
	}

	json.NewDecoder(r.Body).Decode(&req)

	project, err := h.service.Update(r.Context(), id, userID, &req.Name, req.Description)
	if err != nil {
		utils.Error(w, 500, err.Error(), nil)
		return
	}

	utils.Success(w, http.StatusOK, project, "Success")
}

// @Summary Delete Project
// @Tags Project
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Project ID"
// @Success 201 {object} []repository.Project
// @Router /projects/{id} [delete]
func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := middleware.GetUserID(r)

	err := h.service.Delete(r.Context(), id, userID)
	if err != nil {
		utils.Error(w, 500, err.Error(), nil)
		return
	}

	utils.Success(w, http.StatusOK, nil, "Project Deleted!!")
}
