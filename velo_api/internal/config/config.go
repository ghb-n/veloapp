package config

import (
	"log"
	"os"

	"go.uber.org/fx"
)

var ConfigModule = fx.Module("config",
	fx.Provide(
		ConfigLoad,
	),
)

type Config struct {
	DatabaseUrl string
	Port        string
	JWTSecret   string
}

func ConfigLoad() *Config {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is missing!")
	}

	cfg := &Config{
		DatabaseUrl: dsn,
	}

	return cfg
}
