package service

import "github.com/Valentin-Makurin/gophkeeper/internal/server/repository"

type Services struct {
	Auth *AuthService
	Sync *SyncService
}

func NewServices(repo repository.Repository, jwtSecret string, expiresIn int) *Services {
	return &Services{
		Auth: NewAuthService(repo, jwtSecret, expiresIn),
		Sync: NewSyncService(repo),
	}
}
