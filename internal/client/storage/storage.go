package storage

import (
	"context"
	"fmt"

	"github.com/Valentin-Makurin/gophkeeper/internal/client/config"
	"github.com/Valentin-Makurin/gophkeeper/internal/client/models"
	"github.com/Valentin-Makurin/gophkeeper/internal/client/storage/postgres"
)

type Storage interface {
	GetAllSecrets(ctx context.Context) ([]*models.LocalSecret, error)
	GetSecretByID(ctx context.Context, id string) (*models.LocalSecret, error)
	UpsertSecret(ctx context.Context, secret *models.LocalSecret) error
	DeleteSecret(ctx context.Context, id string) error
	Close() error
}

func NewPostgresStorage(ctx context.Context, cfg config.Config) (Storage, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)
	return postgres.New(ctx, dsn)
}
