package models

import (
	"testing"
	"time"
)

func TestTaskStatus_Constants(t *testing.T) {
	if TaskStatusTodo != "todo" {
		t.Errorf("TaskStatusTodo = %q, want todo", TaskStatusTodo)
	}
	if TaskStatusInProgress != "in_progress" {
		t.Errorf("TaskStatusInProgress = %q, want in_progress", TaskStatusInProgress)
	}
	if TaskStatusDone != "done" {
		t.Errorf("TaskStatusDone = %q, want done", TaskStatusDone)
	}
}

func TestTaskFilter_Empty(t *testing.T) {
	var f TaskFilter
	if f.Status != nil || f.Priority != nil || f.DueBefore != nil || f.DueAfter != nil {
		t.Error("empty TaskFilter should have all nil fields")
	}
}

func TestTaskCreateInput_WithOptionalFields(t *testing.T) {
	due := time.Now().Add(24 * time.Hour)
	input := TaskCreateInput{
		Title:       "Test",
		Description: "Desc",
		Status:      ptrTaskStatus(TaskStatusInProgress),
		Priority:    ptrTaskPriority(TaskPriorityHigh),
		DueDate:     &due,
	}
	if input.Title != "Test" || *input.Status != TaskStatusInProgress {
		t.Error("TaskCreateInput fields not set as expected")
	}
}

func ptrTaskStatus(s TaskStatus) *TaskStatus       { return &s }
func ptrTaskPriority(p TaskPriority) *TaskPriority { return &p }
