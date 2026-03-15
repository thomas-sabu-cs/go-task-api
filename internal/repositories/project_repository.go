package repositories

import (
	"database/sql"
	"go-task-api/internal/models"
)

// ProjectRepository defines persistence operations for projects.
type ProjectRepository interface {
	Create(userID int, name string) (*models.Project, error)
	GetByID(id int) (*models.Project, error)
	ListByUserID(userID int) ([]*models.Project, error)
	Update(id int, name string) (*models.Project, error)
	Delete(id int) error
}

type projectRepository struct {
	db *sql.DB
}

// NewProjectRepository returns a new ProjectRepository.
func NewProjectRepository(db *sql.DB) ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) Create(userID int, name string) (*models.Project, error) {
	var p models.Project
	err := r.db.QueryRow(`
		INSERT INTO projects (user_id, name) VALUES ($1, $2)
		RETURNING id, user_id, name, created_at, updated_at
	`, userID, name).Scan(&p.ID, &p.UserID, &p.Name, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *projectRepository) GetByID(id int) (*models.Project, error) {
	var p models.Project
	err := r.db.QueryRow(`
		SELECT id, user_id, name, created_at, updated_at FROM projects WHERE id = $1
	`, id).Scan(&p.ID, &p.UserID, &p.Name, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *projectRepository) ListByUserID(userID int) ([]*models.Project, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, name, created_at, updated_at FROM projects WHERE user_id = $1 ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*models.Project
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, &p)
	}
	return list, rows.Err()
}

func (r *projectRepository) Update(id int, name string) (*models.Project, error) {
	var p models.Project
	err := r.db.QueryRow(`
		UPDATE projects SET name = $1, updated_at = NOW() WHERE id = $2
		RETURNING id, user_id, name, created_at, updated_at
	`, name, id).Scan(&p.ID, &p.UserID, &p.Name, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *projectRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM projects WHERE id = $1`, id)
	return err
}
