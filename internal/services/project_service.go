package services

import (
	"errors"

	"go-task-api/internal/models"
	"go-task-api/internal/repositories"
)

var (
	ErrProjectNotFound = errors.New("project not found")
	ErrForbidden       = errors.New("forbidden")
)

// ProjectService implements project use cases.
type ProjectService struct {
	repo repositories.ProjectRepository
}

// NewProjectService returns a new ProjectService.
func NewProjectService(repo repositories.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

// Create creates a project for the given user.
func (s *ProjectService) Create(userID int, input models.ProjectCreateInput) (*models.Project, error) {
	return s.repo.Create(userID, input.Name)
}

// GetByID returns a project if it belongs to the user.
func (s *ProjectService) GetByID(id, userID int) (*models.Project, error) {
	p, err := s.repo.GetByID(id)
	if err != nil || p == nil {
		return nil, ErrProjectNotFound
	}
	if p.UserID != userID {
		return nil, ErrForbidden
	}
	return p, nil
}

// ListByUserID returns all projects for the user.
func (s *ProjectService) ListByUserID(userID int) ([]*models.Project, error) {
	return s.repo.ListByUserID(userID)
}

// Update updates a project if it belongs to the user.
func (s *ProjectService) Update(id, userID int, input models.ProjectUpdateInput) (*models.Project, error) {
	p, err := s.repo.GetByID(id)
	if err != nil || p == nil {
		return nil, ErrProjectNotFound
	}
	if p.UserID != userID {
		return nil, ErrForbidden
	}
	name := p.Name
	if input.Name != nil {
		name = *input.Name
	}
	return s.repo.Update(id, name)
}

// Delete deletes a project if it belongs to the user.
func (s *ProjectService) Delete(id, userID int) error {
	p, err := s.repo.GetByID(id)
	if err != nil || p == nil {
		return ErrProjectNotFound
	}
	if p.UserID != userID {
		return ErrForbidden
	}
	return s.repo.Delete(id)
}
