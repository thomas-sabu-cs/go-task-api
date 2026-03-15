package services

import (
	"errors"

	"go-task-api/internal/models"
	"go-task-api/internal/repositories"
)

var (
	ErrTaskNotFound = errors.New("task not found")
)

// TaskService implements task use cases.
type TaskService struct {
	taskRepo    repositories.TaskRepository
	projectRepo repositories.ProjectRepository
}

// NewTaskService returns a new TaskService.
func NewTaskService(taskRepo repositories.TaskRepository, projectRepo repositories.ProjectRepository) *TaskService {
	return &TaskService{taskRepo: taskRepo, projectRepo: projectRepo}
}

// Create creates a task in a project; verifies project belongs to user.
func (s *TaskService) Create(projectID, userID int, input models.TaskCreateInput) (*models.Task, error) {
	p, err := s.projectRepo.GetByID(projectID)
	if err != nil || p == nil || p.UserID != userID {
		return nil, ErrProjectNotFound
	}
	return s.taskRepo.Create(projectID, &input)
}

// GetByID returns a task if its project belongs to the user.
func (s *TaskService) GetByID(id, userID int) (*models.Task, error) {
	t, err := s.taskRepo.GetByID(id)
	if err != nil || t == nil {
		return nil, ErrTaskNotFound
	}
	p, err := s.projectRepo.GetByID(t.ProjectID)
	if err != nil || p == nil || p.UserID != userID {
		return nil, ErrForbidden
	}
	return t, nil
}

// ListByProjectID returns tasks for a project (with optional filter) if project belongs to user.
func (s *TaskService) ListByProjectID(projectID, userID int, filter *models.TaskFilter) ([]*models.Task, error) {
	p, err := s.projectRepo.GetByID(projectID)
	if err != nil || p == nil || p.UserID != userID {
		return nil, ErrProjectNotFound
	}
	return s.taskRepo.ListByProjectID(projectID, filter)
}

// Update updates a task if its project belongs to the user.
func (s *TaskService) Update(id, userID int, input models.TaskUpdateInput) (*models.Task, error) {
	t, err := s.taskRepo.GetByID(id)
	if err != nil || t == nil {
		return nil, ErrTaskNotFound
	}
	p, err := s.projectRepo.GetByID(t.ProjectID)
	if err != nil || p == nil || p.UserID != userID {
		return nil, ErrForbidden
	}
	return s.taskRepo.Update(id, &input)
}

// Delete deletes a task if its project belongs to the user.
func (s *TaskService) Delete(id, userID int) error {
	t, err := s.taskRepo.GetByID(id)
	if err != nil || t == nil {
		return ErrTaskNotFound
	}
	p, err := s.projectRepo.GetByID(t.ProjectID)
	if err != nil || p == nil || p.UserID != userID {
		return ErrForbidden
	}
	return s.taskRepo.Delete(id)
}
