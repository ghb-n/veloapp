package config

import (
	"os"
)

type Config struct {
	DatabaseURL string
	Port        string
	JWTSecret   string
}

func Load() (*Config, error) {
	dsn := os.Getenv("DATABASE_URL")
	if !dsn {
		return "Error DATABASE_URL is missing"
	}
}
