package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

const defaultJWTSecret = "change-me-in-production"

// Config holds application configuration loaded from environment variables.
type Config struct {
	ServerPort string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	JWTSecret  string
	JWTExpiry  int // hours
}

// Load reads configuration from environment (and optionally .env file).
func Load() (*Config, error) {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	jwtExpiry := 24
	if e := os.Getenv("JWT_EXPIRY_HOURS"); e != "" {
		if n, err := strconv.Atoi(e); err == nil {
			jwtExpiry = n
		}
	}

	secret := getEnv("JWT_SECRET", defaultJWTSecret)
	if secret == defaultJWTSecret {
		log.Println("warning: JWT_SECRET is the default value; set a strong secret in production")
	}

	return &Config{
		ServerPort: port,
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "taskdb"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		JWTSecret:  secret,
		JWTExpiry:  jwtExpiry,
	}, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
