package config

import (
	"crypto/rand"
	"encoding/binary"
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
	NodeIDRandom      bool
	LogLevel          string
	DBMaxConns        int32
	DBMinConns        int32
	DBConnMaxLifetime time.Duration
	DBConnMaxIdleTime time.Duration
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

	// Snowflake node id: when SNOWFLAKE_NODE_ID is unset, pick a random one so
	// multi-instance deployments don't silently share node 1 (which would
	// break ID uniqueness). Set it explicitly per instance in production.
	nodeID := int64(getEnvInt("SNOWFLAKE_NODE_ID", -1))
	nodeIDRandom := false
	if nodeID < 0 {
		buf := make([]byte, 2)
		if _, err := rand.Read(buf); err == nil {
			nodeID = int64(binary.BigEndian.Uint16(buf)) % 1024
		} else {
			nodeID = 1
		}
		nodeIDRandom = true
	}

	cfg := &Config{
		DatabaseURL:       dsn,
		Port:              getEnv("GRPC_PORT", "50051"),
		JWTSecret:         secret,
		JWTAccessTokenTTL: getEnvDuration("JWT_ACCESS_TOKEN_TTL", 15*time.Minute),
		BcryptCost:        getEnvInt("BCRYPT_COST", 12),
		SnowflakeNodeID:   nodeID,
		NodeIDRandom:      nodeIDRandom,
		LogLevel:          getEnv("LOG_LEVEL", "info"),
		DBMaxConns:        int32(getEnvInt("DB_MAX_OPEN_CONNS", 25)),
		DBMinConns:        int32(getEnvInt("DB_MAX_IDLE_CONNS", 5)),
		DBConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		DBConnMaxIdleTime: getEnvDuration("DB_CONN_MAX_IDLE_TIME", time.Minute),
	}

	if cfg.BcryptCost < 4 || cfg.BcryptCost > 31 {
		return nil, fmt.Errorf("BCRYPT_COST out of range: %d", cfg.BcryptCost)
	}
	if cfg.SnowflakeNodeID < 0 || cfg.SnowflakeNodeID > 1023 {
		return nil, fmt.Errorf("SNOWFLAKE_NODE_ID out of range (0-1023): %d", cfg.SnowflakeNodeID)
	}
	if cfg.DBMinConns < 0 || cfg.DBMaxConns < 1 || cfg.DBMinConns > cfg.DBMaxConns {
		return nil, fmt.Errorf("DB pool out of range: DB_MAX_IDLE_CONNS=%d DB_MAX_OPEN_CONNS=%d", cfg.DBMinConns, cfg.DBMaxConns)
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
