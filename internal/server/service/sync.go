package service

import (
	"context"

	pb "github.com/Valentin-Makurin/gophkeeper/internal/proto/gen"
	"github.com/Valentin-Makurin/gophkeeper/internal/server/repository"
)

type SyncService struct {
	repo repository.Repository
}

func NewSyncService(repo repository.Repository) *SyncService {
	return &SyncService{repo: repo}
}

func (s *SyncService) Sync(ctx context.Context, userID string, localVersions []*pb.EntryVersion) ([]*pb.EncryptedSecret, []string, error) {
	secrets, err := s.repo.GetSecrets(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	deletedIDs, err := s.repo.GetDeletedSecrets(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	return secrets, deletedIDs, nil
}

func (s *SyncService) Upload(ctx context.Context, userID string, entries []*pb.EncryptedSecret) ([]*pb.UploadResponse_EntryResult, error) {
	err := s.repo.SaveSecrets(ctx, userID, entries)
	if err != nil {
		return nil, err
	}

	var results []*pb.UploadResponse_EntryResult
	for _, entry := range entries {
		results = append(results, &pb.UploadResponse_EntryResult{
			Id:         entry.Id,
			NewVersion: entry.Version,
			Success:    true,
		})
	}

	return results, nil
}

func (s *SyncService) Download(ctx context.Context, userID string, ids []string, filter pb.DataType) ([]*pb.EncryptedSecret, error) {
	return s.repo.GetSecretsByIDs(ctx, userID, ids, filter)
}
