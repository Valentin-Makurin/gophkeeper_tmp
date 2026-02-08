package handler

import (
	"context"
	"log"

	pb "github.com/Valentin-Makurin/gophkeeper/internal/proto/gen"
	"github.com/Valentin-Makurin/gophkeeper/internal/server/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthHandler struct {
	pb.UnimplementedAuthServiceServer
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	log.Printf("Register attempt for user: %s", req.GetLogin())

	userID, err := h.authService.Register(ctx, req.GetLogin(), req.GetPasswordHash())
	if err != nil {
		if err == service.ErrUserAlreadyExists {
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		}
		log.Printf("Register error: %v", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &pb.RegisterResponse{UserId: userID}, nil
}

func (h *AuthHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	log.Printf("Login attempt for user: %s", req.GetLogin())

	token, userID, expiresAt, err := h.authService.Login(ctx, req.GetLogin(), req.GetPasswordHash())
	if err != nil {
		if err == service.ErrInvalidCredentials {
			return nil, status.Error(codes.Unauthenticated, "invalid credentials")
		}
		log.Printf("Login error: %v", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &pb.LoginResponse{
		Token:     token,
		UserId:    userID,
		ExpiresAt: timestamppb.New(expiresAt),
	}, nil
}
