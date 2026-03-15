package services

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go-task-api/internal/config"
	"go-task-api/internal/models"
	"go-task-api/internal/repositories"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
)

// AuthService handles authentication (register, login, JWT).
type AuthService struct {
	userRepo repositories.UserRepository
	cfg      *config.Config
}

// NewAuthService returns a new AuthService.
func NewAuthService(userRepo repositories.UserRepository, cfg *config.Config) *AuthService {
	return &AuthService{userRepo: userRepo, cfg: cfg}
}

// Register creates a user and returns the user (no token in this scaffold; caller may call Login).
func (s *AuthService) Register(input models.UserCreateInput) (*models.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return s.userRepo.Create(input.Email, string(hash))
}

// Login validates credentials and returns a JWT and user.
func (s *AuthService) Login(input models.UserLoginInput) (token string, user *models.User, err error) {
	user, err = s.userRepo.GetByEmail(input.Email)
	if err != nil || user == nil {
		return "", nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}
	token, err = s.generateJWT(user.ID)
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}

// generateJWT creates a signed JWT for the user.
func (s *AuthService) generateJWT(userID int) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(time.Duration(s.cfg.JWTExpiry) * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(s.cfg.JWTSecret))
}
