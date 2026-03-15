package models

import "time"

// User represents a user in the system.
type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"` // never marshal to JSON
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserCreateInput is the payload for creating a user.
type UserCreateInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UserLoginInput is the payload for login.
type UserLoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
