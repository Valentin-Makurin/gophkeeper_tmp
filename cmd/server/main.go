package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	pb "github.com/Valentin-Makurin/gophkeeper/internal/proto/gen"
	"github.com/Valentin-Makurin/gophkeeper/internal/server/config"
	"github.com/Valentin-Makurin/gophkeeper/internal/server/handler"
	"github.com/Valentin-Makurin/gophkeeper/internal/server/handler/middleware"
	"github.com/Valentin-Makurin/gophkeeper/internal/server/repository/postgres"
	"github.com/Valentin-Makurin/gophkeeper/internal/server/service"
	"google.golang.org/grpc/reflection"

	"google.golang.org/grpc"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	repo, err := postgres.New(ctx, *cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer repo.Close()

	services := service.NewServices(repo, cfg.JWT.SecretKey, cfg.JWT.ExpiresIn)

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(middleware.AuthInterceptor(services.Auth)))

	reflection.Register(grpcServer)

	authHandler := handler.NewAuthHandler(services.Auth)
	syncHandler := handler.NewSyncHandler(services.Sync)

	pb.RegisterAuthServiceServer(grpcServer, authHandler)
	pb.RegisterSyncServiceServer(grpcServer, syncHandler)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("Server starting on %s", addr)

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")
	grpcServer.GracefulStop()
	log.Println("Server stopped")
}
