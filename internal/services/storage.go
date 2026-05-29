// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/config"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
)

// StorageService wraps MinIO object storage operations for application services.
type StorageService struct {
	internalClient *minio.Client
	publicClient   *minio.Client
	cfg            *config.StorageConfig
}

// NewStorageService creates a StorageService with internal and public MinIO clients.
func NewStorageService(internalClient, publicClient *minio.Client, storageCfg *config.StorageConfig) *StorageService {
	return &StorageService{
		internalClient: internalClient,
		publicClient:   publicClient,
		cfg:            storageCfg,
	}
}

// PresignedPutURL creates a temporary browser-facing URL for uploading an object.
func (s *StorageService) PresignedPutURL(ctx context.Context, objectKey string, expires time.Duration) (string, error) {
	url, err := s.publicClient.PresignedPutObject(ctx, s.cfg.Bucket, objectKey, expires)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}

// PublicObjectURL returns the browser-facing URL for a stored object.
func (s *StorageService) PublicObjectURL(objectKey string) string {
	if s.cfg.PublicEndpoint == "" || s.cfg.Bucket == "" || objectKey == "" {
		return ""
	}

	scheme := "http"
	if s.cfg.UseSSL {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", scheme, strings.TrimRight(s.cfg.PublicEndpoint, "/"), s.cfg.Bucket, strings.TrimLeft(objectKey, "/"))
}

// StatObject returns metadata for an object in the configured storage bucket.
func (s *StorageService) StatObject(ctx context.Context, objectKey string) (minio.ObjectInfo, error) {
	return s.internalClient.StatObject(ctx, s.cfg.Bucket, objectKey, minio.StatObjectOptions{})
}

// GetObject opens an object from the configured storage bucket.
func (s *StorageService) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	return s.internalClient.GetObject(ctx, s.cfg.Bucket, objectKey, minio.GetObjectOptions{})
}

// DeleteObject removes an object from the configured storage bucket.
func (s *StorageService) DeleteObject(ctx context.Context, objectKey string) error {
	return s.internalClient.RemoveObject(ctx, s.cfg.Bucket, objectKey, minio.RemoveObjectOptions{})
}

// IsObjectNotFound reports whether a storage error means the object is missing.
func (s *StorageService) IsObjectNotFound(err error) bool {
	if err == nil {
		return false
	}

	res := minio.ToErrorResponse(err)
	return res.Code == "NoSuchKey" || res.Code == "NoSuchBucket" || res.Code == "NotFound"
}
