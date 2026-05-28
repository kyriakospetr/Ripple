package services

import (
	"context"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
)

// StorageService wraps MinIO object storage operations for application services.
type StorageService struct {
	internalClient *minio.Client
	publicClient   *minio.Client
}

// NewStorageService creates a StorageService with internal and public MinIO clients.
func NewStorageService(internalClient, publicClient *minio.Client) *StorageService {
	return &StorageService{
		internalClient: internalClient,
		publicClient:   publicClient,
	}
}

// PresignedPutURL creates a temporary browser-facing URL for uploading an object.
func (s *StorageService) PresignedPutURL(ctx context.Context, bucket, objectKey string, expires time.Duration) (string, error) {
	url, err := s.publicClient.PresignedPutObject(ctx, bucket, objectKey, expires)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}

// StatObject returns metadata for an object in the configured storage bucket.
func (s *StorageService) StatObject(ctx context.Context, bucket, objectKey string) (minio.ObjectInfo, error) {
	return s.internalClient.StatObject(ctx, bucket, objectKey, minio.StatObjectOptions{})
}

// GetObject opens an object from the configured storage bucket.
func (s *StorageService) GetObject(ctx context.Context, bucket, objectKey string) (io.ReadCloser, error) {
	return s.internalClient.GetObject(ctx, bucket, objectKey, minio.GetObjectOptions{})
}

// DeleteObject removes an object from the configured storage bucket.
func (s *StorageService) DeleteObject(ctx context.Context, bucket, objectKey string) error {
	return s.internalClient.RemoveObject(ctx, bucket, objectKey, minio.RemoveObjectOptions{})
}

// IsObjectNotFound reports whether a storage error means the object is missing.
func (s *StorageService) IsObjectNotFound(err error) bool {
	if err == nil {
		return false
	}

	res := minio.ToErrorResponse(err)
	return res.Code == "NoSuchKey" || res.Code == "NoSuchBucket" || res.Code == "NotFound"
}
