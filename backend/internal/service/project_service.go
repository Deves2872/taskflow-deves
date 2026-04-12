package service

import (
	"context"
	"errors"
	"taskflow/internal/models"
	"taskflow/internal/repository"

	"github.com/google/uuid"
)

type ProjectService struct {
	repo *repository.ProjectRepository
}

func NewProjectService(repo *repository.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) Create(ctx context.Context, userID, name string, desc *string) (repository.Project, error) {
	project := repository.Project{
		ID:          uuid.New(),
		Name:        name,
		Description: desc,
		OwnerID:     uuid.MustParse(userID),
	}

	err := s.repo.Create(ctx, project)
	if err != nil {
		if err == models.ErrNotFound {
			return repository.Project{}, err
		}
	}
	return project, err
}

func (s *ProjectService) GetProjects(ctx context.Context, userID string) ([]repository.Project, error) {
	return s.repo.GetByOwner(ctx, userID)
}

func isValidUUID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil
}

func (s *ProjectService) GetByID(ctx context.Context, projectID, userID string) ([]repository.Project, error) {
	if !isValidUUID(projectID) {
		return nil, errors.ErrUnsupported
	}
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return nil, models.ErrNotFound
	}

	if project.OwnerID.String() != userID {
		return nil, models.ErrForbidden
	}

	return []repository.Project{*project}, nil
}

func (s *ProjectService) Update(ctx context.Context, projectID, userID string, name *string, desc *string) ([]repository.Project, error) {
	project, err := s.repo.GetByID(ctx, projectID)
	if err == models.ErrNotFound {
		return nil, models.ErrNotFound
	}

	if project.OwnerID.String() != userID {
		return nil, models.ErrForbidden
	}

	// 🔥 Create updated copy
	updatedProject := *project // copy struct

	// Apply changes
	if name != nil && *name != "" && *name != project.Name {
		updatedProject.Name = *name
	}

	if desc != nil {
		if project.Description == nil || *desc != *project.Description {
			updatedProject.Description = desc
		}
	}

	// 🔥 No changes
	if updatedProject.Name == project.Name &&
		((updatedProject.Description == nil && project.Description == nil) ||
			(updatedProject.Description != nil && project.Description != nil && *updatedProject.Description == *project.Description)) {
		return []repository.Project{*project}, nil
	}

	// 🔥 Update DB
	err = s.repo.UpdatePartial(ctx, projectID, name, desc)
	if err != nil {
		return nil, err
	}

	return []repository.Project{updatedProject}, nil
}

func (s *ProjectService) Delete(ctx context.Context, projectID, userID string) error {
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		if err == models.ErrNotFound {
			return models.ErrNotFound
		}

		if project.OwnerID.String() != userID {
			return models.ErrForbidden
		}
		return err
	}

	return s.repo.Delete(ctx, projectID)
}
