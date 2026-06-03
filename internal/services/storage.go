// Package services provides business logic for the application.
package services

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/config"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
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

// ValidateImageUpload verifies an uploaded image object and deletes rejected uploads.
func (s *StorageService) ValidateImageUpload(ctx context.Context, objectKey string, maxSizeBytes int64, notFoundMessage, tooLargeMessage string) error {
	info, err := s.StatObject(ctx, objectKey)
	if err != nil {
		if s.IsObjectNotFound(err) {
			return apperrors.NewBadRequest(notFoundMessage)
		}
		return err
	}

	if info.Size > maxSizeBytes {
		if deleteErr := s.DeleteObject(ctx, objectKey); deleteErr != nil {
			return deleteErr
		}
		return apperrors.NewBadRequest(tooLargeMessage)
	}

	expectedFormat, err := imageFormat(info.ContentType)
	if err != nil {
		return s.deleteRejectedImageUpload(ctx, objectKey, err)
	}

	object, err := s.GetObject(ctx, objectKey)
	if err != nil {
		if s.IsObjectNotFound(err) {
			return apperrors.NewBadRequest(notFoundMessage)
		}
		return err
	}

	validateErr := validateImageBytes(object, expectedFormat)
	if closeErr := object.Close(); closeErr != nil {
		return closeErr
	}
	if validateErr != nil {
		return s.deleteRejectedImageUpload(ctx, objectKey, validateErr)
	}

	return nil
}

func (s *StorageService) deleteRejectedImageUpload(ctx context.Context, objectKey string, reason error) error {
	if err := s.DeleteObject(ctx, objectKey); err != nil {
		return err
	}
	return reason
}

// ImageExtension returns the storage file extension for a supported image content type.
func (s *StorageService) ImageExtension(contentType string) (string, error) {
	return imageExtension(contentType)
}

func imageExtension(contentType string) (string, error) {
	switch normalizeContentType(contentType) {
	case "image/jpeg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	default:
		return "", apperrors.NewBadRequest("unsupported image content_type")
	}
}

// ImageFormat returns the Go image decoder format for a supported image content type.
func imageFormat(contentType string) (string, error) {
	switch normalizeContentType(contentType) {
	case "image/jpeg":
		return "jpeg", nil
	case "image/png":
		return "png", nil
	default:
		return "", apperrors.NewBadRequest("unsupported image content_type")
	}
}

// ValidateImageBytes verifies that a reader contains a valid image matching the expected format.
func validateImageBytes(r io.Reader, expectedFormat string) error {
	_, format, err := image.DecodeConfig(r)
	if err != nil {
		return apperrors.NewBadRequest("image upload must be a valid JPEG or PNG image")
	}
	if format != expectedFormat {
		return apperrors.NewBadRequest("image format does not match content_type")
	}
	return nil
}

func normalizeContentType(contentType string) string {
	return strings.ToLower(strings.TrimSpace(contentType))
}

// NewUserObjectKey creates a user-scoped object key for storage.
func (s *StorageService) NewUserObjectKey(collection string, userID uuid.UUID, ext string) string {
	return newUserObjectKey(collection, userID, ext)
}

func newUserObjectKey(collection string, userID uuid.UUID, ext string) string {
	return fmt.Sprintf("%s/%s/%s%s", collection, userID.String(), uuid.NewString(), ext)
}

// IsUserObjectKey reports whether objectKey belongs under a user's storage collection.
func (s *StorageService) IsUserObjectKey(collection string, userID uuid.UUID, objectKey string) bool {
	return isUserObjectKey(collection, userID, objectKey)
}

func isUserObjectKey(collection string, userID uuid.UUID, objectKey string) bool {
	return strings.HasPrefix(objectKey, collection+"/"+userID.String()+"/")
}
