// Package config loads application settings from environment variables.
// It reads a .env file if present, then falls back to actual env vars.
package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds DB url, JWT secret and server address for the application.
type Config struct {
	DatabaseURL string
	JWTSecret   string
	ServerAddr  string
}

// Load reads .env (if present) and returns a populated Config.
func Load() *Config {
	if err := godotenv.Load(); err != nil {
		// Not an error — in production the env vars are injected directly.
		log.Println("No .env file found, reading from environment")
	}

	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/soccer_manager?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "some-random-jwt-secret-key"),
		ServerAddr:  getEnv("SERVER_ADDR", ":8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
