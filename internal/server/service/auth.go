package service

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/Valentin-Makurin/gophkeeper/internal/server/repository"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserAlreadyExists  = errors.New("user already exists")
)

type AuthService struct {
	repo      repository.Repository
	jwtSecret []byte
	expiresIn time.Duration
}

func NewAuthService(repo repository.Repository, jwtSecret string, expiresIn int) *AuthService {
	return &AuthService{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
		expiresIn: time.Duration(expiresIn) * time.Hour,
	}
}

func (s *AuthService) Register(ctx context.Context, login string, passwordHash []byte) (string, error) {
	_, err := s.repo.GetUserByLogin(ctx, login)
	if err == nil {
		return "", ErrUserAlreadyExists
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return "", err
	}

	userID, err := s.repo.CreateUser(ctx, login, passwordHash)
	if err != nil {
		return "", err
	}

	return userID, nil
}

func (s *AuthService) Login(ctx context.Context, login string, passwordHash []byte) (string, string, time.Time, error) {
	user, err := s.repo.GetUserByLogin(ctx, login)
	if err != nil {
		return "", "", time.Time{}, ErrInvalidCredentials
	}

	if !bytes.Equal(user.PasswordHash, passwordHash) {
		return "", "", time.Time{}, ErrInvalidCredentials
	}

	expiresAt := time.Now().Add(s.expiresIn)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     expiresAt.Unix(),
		"iat":     time.Now().Unix(),
	})

	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", "", time.Time{}, err
	}

	return tokenString, user.ID, expiresAt, nil
}

func (s *AuthService) ValidateToken(ctx context.Context, tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})

	if err != nil {
		return "", err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if userID, ok := claims["user_id"].(string); ok {
			return userID, nil
		}
	}

	return "", errors.New("invalid token")
}
