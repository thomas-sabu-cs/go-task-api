package repositories

import (
	"database/sql"
	"strconv"

	"go-task-api/internal/models"
)

// TaskRepository defines persistence operations for tasks.
type TaskRepository interface {
	Create(projectID int, t *models.TaskCreateInput) (*models.Task, error)
	GetByID(id int) (*models.Task, error)
	ListByProjectID(projectID int, filter *models.TaskFilter) ([]*models.Task, error)
	Update(id int, input *models.TaskUpdateInput) (*models.Task, error)
	Delete(id int) error
}

type taskRepository struct {
	db *sql.DB
}

// NewTaskRepository returns a new TaskRepository.
func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(projectID int, input *models.TaskCreateInput) (*models.Task, error) {
	status := string(models.TaskStatusTodo)
	if input.Status != nil {
		status = string(*input.Status)
	}
	priority := string(models.TaskPriorityMedium)
	if input.Priority != nil {
		priority = string(*input.Priority)
	}
	var task models.Task
	err := r.db.QueryRow(`
		INSERT INTO tasks (project_id, title, description, status, priority, due_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, project_id, title, description, status, priority, due_date, created_at, updated_at
	`, projectID, input.Title, input.Description, status, priority, input.DueDate).Scan(
		&task.ID, &task.ProjectID, &task.Title, &task.Description,
		&task.Status, &task.Priority, &task.DueDate, &task.CreatedAt, &task.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *taskRepository) GetByID(id int) (*models.Task, error) {
	var t models.Task
	err := r.db.QueryRow(`
		SELECT id, project_id, title, description, status, priority, due_date, created_at, updated_at
		FROM tasks WHERE id = $1
	`, id).Scan(&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.DueDate, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *taskRepository) ListByProjectID(projectID int, filter *models.TaskFilter) ([]*models.Task, error) {
	query := `
		SELECT id, project_id, title, description, status, priority, due_date, created_at, updated_at
		FROM tasks WHERE project_id = $1
	`
	args := []interface{}{projectID}
	argNum := 2
	if filter != nil {
		if filter.Status != nil {
			query += " AND status = $" + strconv.Itoa(argNum)
			args = append(args, string(*filter.Status))
			argNum++
		}
		if filter.Priority != nil {
			query += " AND priority = $" + strconv.Itoa(argNum)
			args = append(args, string(*filter.Priority))
			argNum++
		}
		if filter.DueBefore != nil {
			query += " AND due_date <= $" + strconv.Itoa(argNum)
			args = append(args, *filter.DueBefore)
			argNum++
		}
		if filter.DueAfter != nil {
			query += " AND due_date >= $" + strconv.Itoa(argNum)
			args = append(args, *filter.DueAfter)
			argNum++
		}
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.Priority,
			&t.DueDate, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &t)
	}
	return list, rows.Err()
}

func (r *taskRepository) Update(id int, input *models.TaskUpdateInput) (*models.Task, error) {
	// Load current task then apply non-nil fields (simplified: single UPDATE with COALESCE could be used)
	t, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}
	if input.Title != nil {
		t.Title = *input.Title
	}
	if input.Description != nil {
		t.Description = *input.Description
	}
	if input.Status != nil {
		t.Status = *input.Status
	}
	if input.Priority != nil {
		t.Priority = *input.Priority
	}
	if input.DueDate != nil {
		t.DueDate = input.DueDate
	}

	err = r.db.QueryRow(`
		UPDATE tasks SET title = $1, description = $2, status = $3, priority = $4, due_date = $5, updated_at = NOW()
		WHERE id = $6
		RETURNING id, project_id, title, description, status, priority, due_date, created_at, updated_at
	`, t.Title, t.Description, t.Status, t.Priority, t.DueDate, id).Scan(
		&t.ID, &t.ProjectID, &t.Title, &t.Description, &t.Status, &t.Priority,
		&t.DueDate, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *taskRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM tasks WHERE id = $1`, id)
	return err
}
