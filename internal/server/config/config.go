package config

import (
	"github.com/Valentin-Makurin/gophkeeper/internal/common"
)

type Config struct {
	Server struct {
		Host string
		Port int
	}
	Database struct {
		Host     string
		Port     int
		User     string
		Password string
		Name     string
		SSLMode  string
	}
	JWT struct {
		SecretKey string
		ExpiresIn int
	}
}

func Load() (*Config, error) {
	cfg := &Config{}

	cfg.Server.Host = common.GetEnv("SERVER_HOST", "localhost")
	cfg.Server.Port = common.GetEnvAsInt("SERVER_PORT", 8080)

	cfg.Database.Host = common.GetEnv("DB_HOST", "localhost")
	cfg.Database.Port = common.GetEnvAsInt("DB_PORT", 5433)
	cfg.Database.User = common.GetEnv("DB_USER", "postgres")
	cfg.Database.Password = common.GetEnv("DB_PASSWORD", "postgres")
	cfg.Database.Name = common.GetEnv("DB_NAME", "gophkeeper")
	cfg.Database.SSLMode = common.GetEnv("DB_SSLMODE", "disable")

	cfg.JWT.SecretKey = common.GetEnv("JWT_SECRET", "dev-secret-key-change-in-production")
	cfg.JWT.ExpiresIn = common.GetEnvAsInt("JWT_EXPIRES_IN", 24)

	return cfg, nil
}
