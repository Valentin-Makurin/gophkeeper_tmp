package handler

import (
	"context"
	"log"
	"time"

	pb "github.com/Valentin-Makurin/gophkeeper/internal/proto/gen"
	"github.com/Valentin-Makurin/gophkeeper/internal/server/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SyncHandler struct {
	pb.UnimplementedSyncServiceServer
	syncService *service.SyncService
}

func NewSyncHandler(syncService *service.SyncService) *SyncHandler {
	return &SyncHandler{syncService: syncService}
}

func (h *SyncHandler) Sync(ctx context.Context, req *pb.SyncRequest) (*pb.SyncResponse, error) {
	userID, ok := ctx.Value("user_id").(string)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	log.Printf("Sync request from user: %s", userID)

	secrets, deletedIDs, err := h.syncService.Sync(ctx, userID, req.GetLocalVersions())
	if err != nil {
		log.Printf("Sync error: %v", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &pb.SyncResponse{
		Updates:    secrets,
		DeletedIds: deletedIDs,
		ServerTime: timestamppb.New(time.Now()),
	}, nil
}

func (h *SyncHandler) Upload(ctx context.Context, req *pb.UploadRequest) (*pb.UploadResponse, error) {
	userID, ok := ctx.Value("user_id").(string)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	log.Printf("Upload request from user: %s, entries: %d", userID, len(req.GetEntries()))

	results, err := h.syncService.Upload(ctx, userID, req.GetEntries())
	if err != nil {
		log.Printf("Upload error: %v", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &pb.UploadResponse{Results: results}, nil
}

func (h *SyncHandler) Download(ctx context.Context, req *pb.DownloadRequest) (*pb.DownloadResponse, error) {
	userID, ok := ctx.Value("user_id").(string)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	log.Printf("Download request from user: %s", userID)

	entries, err := h.syncService.Download(ctx, userID, req.GetIds(), req.GetTypeFilter())
	if err != nil {
		log.Printf("Download error: %v", err)
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &pb.DownloadResponse{Entries: entries}, nil
}
