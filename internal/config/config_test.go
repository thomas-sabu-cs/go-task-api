package config

import (
	"os"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	// Clear env to test defaults (optional: use t.Setenv to isolate)
	orig := os.Getenv("PORT")
	os.Unsetenv("PORT")
	defer os.Setenv("PORT", orig)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() err = %v", err)
	}
	if cfg.ServerPort == "" {
		t.Error("ServerPort should not be empty")
	}
	if cfg.DBHost == "" {
		t.Error("DBHost should not be empty")
	}
	if cfg.JWTSecret == "" {
		t.Error("JWTSecret should not be empty")
	}
}
