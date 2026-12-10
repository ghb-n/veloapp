package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"go.uber.org/fx"
)

var ConfigModule = fx.Module("config",
	fx.Provide(Load),
)

type Config struct {
	DatabaseURL       string
	Port              string
	JWTSecret         string
	JWTAccessTokenTTL time.Duration
	BcryptCost        int
	SnowflakeNodeID   int64
	LogLevel          string
}

func Load() (*Config, error) {
	// Load .env when present (local development). Missing file is fine —
	// docker-compose injects env vars directly.
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}

	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must be set and at least 32 characters long")
	}

	cfg := &Config{
		DatabaseURL:       dsn,
		Port:              getEnv("GRPC_PORT", "50051"),
		JWTSecret:         secret,
		JWTAccessTokenTTL: getEnvDuration("JWT_ACCESS_TOKEN_TTL", 15*time.Minute),
		BcryptCost:        getEnvInt("BCRYPT_COST", 12),
		SnowflakeNodeID:   int64(getEnvInt("SNOWFLAKE_NODE_ID", 1)),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
	}

	if cfg.BcryptCost < 4 || cfg.BcryptCost > 31 {
		return nil, fmt.Errorf("BCRYPT_COST out of range: %d", cfg.BcryptCost)
	}
	if cfg.SnowflakeNodeID < 0 || cfg.SnowflakeNodeID > 1023 {
		return nil, fmt.Errorf("SNOWFLAKE_NODE_ID out of range (0-1023): %d", cfg.SnowflakeNodeID)
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}
