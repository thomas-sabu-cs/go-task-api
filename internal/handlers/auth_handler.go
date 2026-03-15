package handlers

import (
	"encoding/json"
	"net/http"

	"go-task-api/internal/httputil"
	"go-task-api/internal/middleware"
	"go-task-api/internal/models"
	"go-task-api/internal/services"
)

// AuthHandler handles auth HTTP requests.
type AuthHandler struct {
	authService *services.AuthService
}

// NewAuthHandler returns a new AuthHandler.
func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register handles POST /auth/register.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.JSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var input models.UserCreateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.JSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if input.Email == "" || input.Password == "" {
		httputil.JSONError(w, http.StatusBadRequest, "email and password required")
		return
	}
	user, err := h.authService.Register(input)
	if err != nil {
		if err == services.ErrEmailExists {
			httputil.JSONError(w, http.StatusConflict, "email already registered")
			return
		}
		httputil.JSONError(w, http.StatusBadRequest, "registration failed")
		return
	}
	httputil.JSON(w, http.StatusCreated, user)
}

// Login handles POST /auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.JSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var input models.UserLoginInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.JSONError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if input.Email == "" || input.Password == "" {
		httputil.JSONError(w, http.StatusBadRequest, "email and password required")
		return
	}
	token, user, err := h.authService.Login(input)
	if err != nil {
		if err == services.ErrInvalidCredentials {
			httputil.JSONError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		httputil.JSONError(w, http.StatusInternalServerError, "login failed")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

// Me returns the current user (requires auth). Password is omitted via User json:"-" tag.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		httputil.JSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	user, err := h.authService.GetUser(userID)
	if err != nil || user == nil {
		httputil.JSONError(w, http.StatusNotFound, "user not found")
		return
	}
	httputil.JSON(w, http.StatusOK, user)
}
