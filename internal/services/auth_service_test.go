package services

import (
	"testing"

	"go-task-api/internal/models"
)

// TestAuthService_Register requires a real or mock UserRepository.
// This is a skeleton: replace with a mock or integration test.
func TestAuthService_Register(t *testing.T) {
	t.Skip("TODO: use mock repository or test container")
	input := models.UserCreateInput{Email: "test@example.com", Password: "secret123"}
	_ = input
}

// TestAuthService_Login_InvalidCredentials can unit-test error path with mock.
func TestAuthService_Login_InvalidCredentials(t *testing.T) {
	t.Skip("TODO: mock UserRepository.GetByEmail to return nil, expect ErrInvalidCredentials")
}
