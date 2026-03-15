package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"go-task-api/internal/middleware"
	"go-task-api/internal/models"
	"go-task-api/internal/services"
)

func parseTime(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}

// TaskHandler handles task HTTP requests.
type TaskHandler struct {
	taskService *services.TaskService
}

// NewTaskHandler returns a new TaskHandler.
func NewTaskHandler(taskService *services.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

func (h *TaskHandler) userID(w http.ResponseWriter, r *http.Request) (int, bool) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return 0, false
	}
	return userID, true
}

// Create handles POST /projects/:projectId/tasks.
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request, projectID int) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input models.TaskCreateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	if input.Title == "" {
		http.Error(w, `{"error":"title required"}`, http.StatusBadRequest)
		return
	}
	task, err := h.taskService.Create(projectID, userID, input)
	if err != nil {
		if err == services.ErrProjectNotFound {
			http.Error(w, `{"error":"project not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"create failed"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(task)
}

// List handles GET /projects/:projectId/tasks with optional query params: status, priority, due_before, due_after.
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request, projectID int) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var filter models.TaskFilter
	if s := r.URL.Query().Get("status"); s != "" {
		st := models.TaskStatus(s)
		filter.Status = &st
	}
	if s := r.URL.Query().Get("priority"); s != "" {
		p := models.TaskPriority(s)
		filter.Priority = &p
	}
	if s := r.URL.Query().Get("due_before"); s != "" {
		if t, err := parseTime(s); err == nil {
			filter.DueBefore = &t
		}
	}
	if s := r.URL.Query().Get("due_after"); s != "" {
		if t, err := parseTime(s); err == nil {
			filter.DueAfter = &t
		}
	}
	var f *models.TaskFilter
	if filter.Status != nil || filter.Priority != nil || filter.DueBefore != nil || filter.DueAfter != nil {
		f = &filter
	}
	list, err := h.taskService.ListByProjectID(projectID, userID, f)
	if err != nil {
		if err == services.ErrProjectNotFound {
			http.Error(w, `{"error":"project not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"list failed"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

// Get handles GET /tasks/:id.
func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request, id int) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	task, err := h.taskService.GetByID(id, userID)
	if err != nil {
		if err == services.ErrTaskNotFound || err == services.ErrForbidden {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"get failed"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(task)
}

// Update handles PUT /tasks/:id.
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request, id int) {
	if r.Method != http.MethodPut {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input models.TaskUpdateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	task, err := h.taskService.Update(id, userID, input)
	if err != nil {
		if err == services.ErrTaskNotFound || err == services.ErrForbidden {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"update failed"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(task)
}

// Delete handles DELETE /tasks/:id.
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request, id int) {
	if r.Method != http.MethodDelete {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	if err := h.taskService.Delete(id, userID); err != nil {
		if err == services.ErrTaskNotFound || err == services.ErrForbidden {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"delete failed"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
