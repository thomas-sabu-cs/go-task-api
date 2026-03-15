package models

import "time"

// Project represents a project that groups tasks.
type Project struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ProjectCreateInput is the payload for creating a project.
type ProjectCreateInput struct {
	Name string `json:"name"`
}

// ProjectUpdateInput is the payload for updating a project.
type ProjectUpdateInput struct {
	Name *string `json:"name,omitempty"`
}
