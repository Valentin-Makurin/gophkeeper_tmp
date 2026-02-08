package repository

import (
	"context"
	"errors"
	"time"

	pb "github.com/Valentin-Makurin/gophkeeper/internal/proto/gen"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrConflict      = errors.New("version conflict")
	ErrInvalidData   = errors.New("invalid data")
)

type Repository interface {
	CreateUser(ctx context.Context, login string, passwordHash []byte) (string, error)
	GetUserByLogin(ctx context.Context, login string) (*User, error)
	GetSecrets(ctx context.Context, userID string) ([]*pb.EncryptedSecret, error)
	GetDeletedSecrets(ctx context.Context, userID string) ([]string, error)
	SaveSecrets(ctx context.Context, userID string, secrets []*pb.EncryptedSecret) error
	GetSecretsByIDs(ctx context.Context, userID string, ids []string, filter pb.DataType) ([]*pb.EncryptedSecret, error)

	Close() error
}

type User struct {
	ID           string
	Login        string
	PasswordHash []byte
	CreatedAt    time.Time
}
