package models

import "time"

// TaskStatus represents the lifecycle state of a task.
type TaskStatus string

const (
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusDone       TaskStatus = "done"
)

// TaskPriority represents priority level.
type TaskPriority string

const (
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
)

// Task represents a single task belonging to a project.
type Task struct {
	ID          int          `json:"id"`
	ProjectID   int          `json:"project_id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Status      TaskStatus   `json:"status"`
	Priority    TaskPriority `json:"priority"`
	DueDate     *time.Time   `json:"due_date,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// TaskCreateInput is the payload for creating a task.
type TaskCreateInput struct {
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Status      *TaskStatus   `json:"status,omitempty"`
	Priority    *TaskPriority `json:"priority,omitempty"`
	DueDate     *time.Time    `json:"due_date,omitempty"`
}

// TaskUpdateInput is the payload for updating a task.
type TaskUpdateInput struct {
	Title       *string       `json:"title,omitempty"`
	Description *string       `json:"description,omitempty"`
	Status      *TaskStatus   `json:"status,omitempty"`
	Priority    *TaskPriority `json:"priority,omitempty"`
	DueDate     *time.Time    `json:"due_date,omitempty"`
}

// TaskFilter is used to filter tasks (e.g. by status, priority, due date).
type TaskFilter struct {
	Status    *TaskStatus   `json:"status,omitempty"`
	Priority  *TaskPriority `json:"priority,omitempty"`
	DueBefore *time.Time    `json:"due_before,omitempty"`
	DueAfter  *time.Time    `json:"due_after,omitempty"`
}
