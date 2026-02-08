package config

import (
	"github.com/Valentin-Makurin/gophkeeper/internal/common"
	"os"
	"path/filepath"
)

type Config struct {
	Server struct {
		Address string
	}
	Database struct {
		Host     string
		Port     int
		User     string
		Password string
		Name     string
		SSLMode  string
	}
	TokenFile      string
	MasterPassword string
}

func Load() *Config {
	cfg := &Config{}

	cfg.Server.Address = common.GetEnv("SERVER_ADDRESS", "localhost:8080")

	cfg.Database.Host = common.GetEnv("CLIENT_DB_HOST", "localhost")
	cfg.Database.Port = common.GetEnvAsInt("CLIENT_DB_PORT", 5434)
	cfg.Database.User = common.GetEnv("CLIENT_DB_USER", "gophkeeper_client")
	cfg.Database.Password = common.GetEnv("CLIENT_DB_PASSWORD", "client_pass")
	cfg.Database.Name = common.GetEnv("CLIENT_DB_NAME", "gophkeeper_local")
	cfg.Database.SSLMode = common.GetEnv("CLIENT_DB_SSLMODE", "disable")

	cfg.MasterPassword = common.GetEnv("MASTER_PASSWORD", "test123")
	home, _ := os.UserHomeDir()
	cfg.TokenFile = filepath.Join(home, ".gophkeeper_token")

	return cfg
}
