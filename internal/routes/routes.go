package routes

import (
	"net/http"
	"strconv"

	"go-task-api/internal/config"
	"go-task-api/internal/handlers"
	"go-task-api/internal/middleware"
)

// Routes sets up HTTP routes and returns the root handler.
func Routes(cfg *config.Config, health *handlers.HealthHandler, auth *handlers.AuthHandler, projects *handlers.ProjectHandler, tasks *handlers.TaskHandler) http.Handler {
	mux := http.NewServeMux()
	authMW := middleware.AuthMiddleware(cfg.JWTSecret)

	// Health (no auth)
	mux.HandleFunc("GET /health", health.Get)

	// Public
	mux.HandleFunc("POST /auth/register", auth.Register)
	mux.HandleFunc("POST /auth/login", auth.Login)

	// Protected
	mux.HandleFunc("GET /auth/me", auth.Me) // will wrap with auth in chain below

	mux.HandleFunc("GET /projects", projects.List)
	mux.HandleFunc("POST /projects", projects.Create)
	mux.HandleFunc("GET /projects/{id}", projectIDHandler(projects.Get))
	mux.HandleFunc("PUT /projects/{id}", projectIDHandler(projects.Update))
	mux.HandleFunc("DELETE /projects/{id}", projectIDHandler(projects.Delete))

	mux.HandleFunc("GET /projects/{id}/tasks", projectIDHandlerTaskList(tasks.List))
	mux.HandleFunc("POST /projects/{id}/tasks", projectIDHandlerTaskCreate(tasks.Create))

	mux.HandleFunc("GET /tasks/{id}", taskIDHandler(tasks.Get))
	mux.HandleFunc("PUT /tasks/{id}", taskIDHandler(tasks.Update))
	mux.HandleFunc("DELETE /tasks/{id}", taskIDHandler(tasks.Delete))

	// Chain: logging -> auth (auth skips POST /auth/register and POST /auth/login)
	withAuth := authMW(mux)
	return middleware.LoggingMiddleware(withAuth)
}

func projectIDHandler(fn func(http.ResponseWriter, *http.Request, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		if idStr == "" {
			http.Error(w, `{"error":"project id required"}`, http.StatusBadRequest)
			return
		}
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			http.Error(w, `{"error":"invalid project id"}`, http.StatusBadRequest)
			return
		}
		fn(w, r, id)
	}
}

func projectIDHandlerTaskList(fn func(http.ResponseWriter, *http.Request, int)) http.HandlerFunc {
	return projectIDHandler(fn)
}

func projectIDHandlerTaskCreate(fn func(http.ResponseWriter, *http.Request, int)) http.HandlerFunc {
	return projectIDHandler(fn)
}

func taskIDHandler(fn func(http.ResponseWriter, *http.Request, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		if idStr == "" {
			http.Error(w, `{"error":"task id required"}`, http.StatusBadRequest)
			return
		}
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			http.Error(w, `{"error":"invalid task id"}`, http.StatusBadRequest)
			return
		}
		fn(w, r, id)
	}
}
