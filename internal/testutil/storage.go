// Package testutil provides shared helpers and fakes for tests.
package testutil

import (
	"Ripple/internal/apperrors"
	"Ripple/internal/config"
	"bytes"
	"context"
	"errors"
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

// TestStorageConfig returns a deterministic storage config for tests.
func TestStorageConfig() *config.StorageConfig {
	return &config.StorageConfig{
		Endpoint:       "minio:9000",
		PublicEndpoint: "storage.test",
		AccessKey:      "test-access-key",
		SecretKey:      "test-secret-key",
		Bucket:         "ripple-test",
		UseSSL:         false,
	}
}

// FakeStorageObject is an in-memory object used by FakeStorageService.
type FakeStorageObject struct {
	Body        []byte
	ContentType string
	Size        int64
}

// FakeStorageService is a configurable object storage service test double.
type FakeStorageService struct {
	PresignedPutURLFn  func(context.Context, string, time.Duration) (string, error)
	PublicObjectURLFn  func(string) string
	StatObjectFn       func(context.Context, string) (minio.ObjectInfo, error)
	GetObjectFn        func(context.Context, string) (io.ReadCloser, error)
	DeleteObjectFn     func(context.Context, string) error
	IsObjectNotFoundFn func(error) bool
	ValidateUploadFn   func(context.Context, string, int64, string, string) error

	Objects           map[string]FakeStorageObject
	DeletedObjectKeys []string
	ObjectNotFoundErr error
	LastPresignedKey  string
	LastPresignedTTL  time.Duration
	LastDeletedKey    string
	LastStatObjectKey string
	LastGetObjectKey  string
}

// NewFakeStorageService returns a fake storage service with empty object storage.
func NewFakeStorageService() *FakeStorageService {
	return &FakeStorageService{
		Objects:           map[string]FakeStorageObject{},
		ObjectNotFoundErr: errors.New("object not found"),
	}
}

// PutObject stores an object in the fake storage service.
func (s *FakeStorageService) PutObject(objectKey string, object FakeStorageObject) {
	if object.Size == 0 && len(object.Body) > 0 {
		object.Size = int64(len(object.Body))
	}
	s.Objects[objectKey] = object
}

// PresignedPutURL records the request and returns a deterministic upload URL unless PresignedPutURLFn is set.
func (s *FakeStorageService) PresignedPutURL(ctx context.Context, objectKey string, expires time.Duration) (string, error) {
	if s.PresignedPutURLFn != nil {
		return s.PresignedPutURLFn(ctx, objectKey, expires)
	}
	s.LastPresignedKey = objectKey
	s.LastPresignedTTL = expires
	return "https://storage.test/upload/" + strings.TrimLeft(objectKey, "/"), nil
}

// PublicObjectURL returns a deterministic public object URL unless PublicObjectURLFn is set.
func (s *FakeStorageService) PublicObjectURL(objectKey string) string {
	if s.PublicObjectURLFn != nil {
		return s.PublicObjectURLFn(objectKey)
	}
	if objectKey == "" {
		return ""
	}
	return "https://storage.test/ripple-test/" + strings.TrimLeft(objectKey, "/")
}

// StatObject returns object metadata from memory unless StatObjectFn is set.
func (s *FakeStorageService) StatObject(ctx context.Context, objectKey string) (minio.ObjectInfo, error) {
	if s.StatObjectFn != nil {
		return s.StatObjectFn(ctx, objectKey)
	}
	s.LastStatObjectKey = objectKey

	object, ok := s.Objects[objectKey]
	if !ok {
		return minio.ObjectInfo{}, s.ObjectNotFoundErr
	}
	return minio.ObjectInfo{
		Key:         objectKey,
		Size:        objectSize(object),
		ContentType: object.ContentType,
	}, nil
}

// GetObject returns an in-memory object reader unless GetObjectFn is set.
func (s *FakeStorageService) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	if s.GetObjectFn != nil {
		return s.GetObjectFn(ctx, objectKey)
	}
	s.LastGetObjectKey = objectKey

	object, ok := s.Objects[objectKey]
	if !ok {
		return nil, s.ObjectNotFoundErr
	}
	return io.NopCloser(bytes.NewReader(object.Body)), nil
}

// DeleteObject deletes an object from memory unless DeleteObjectFn is set.
func (s *FakeStorageService) DeleteObject(ctx context.Context, objectKey string) error {
	if s.DeleteObjectFn != nil {
		return s.DeleteObjectFn(ctx, objectKey)
	}
	s.LastDeletedKey = objectKey
	s.DeletedObjectKeys = append(s.DeletedObjectKeys, objectKey)
	delete(s.Objects, objectKey)
	return nil
}

// ValidateImageUpload validates an uploaded image object unless ValidateUploadFn is set.
func (s *FakeStorageService) ValidateImageUpload(ctx context.Context, objectKey string, maxSizeBytes int64, notFoundMessage, tooLargeMessage string) error {
	if s.ValidateUploadFn != nil {
		return s.ValidateUploadFn(ctx, objectKey, maxSizeBytes, notFoundMessage, tooLargeMessage)
	}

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

	expectedFormat, err := s.imageFormat(info.ContentType)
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

// IsObjectNotFound reports whether err is the fake not-found error unless IsObjectNotFoundFn is set.
func (s *FakeStorageService) IsObjectNotFound(err error) bool {
	if s.IsObjectNotFoundFn != nil {
		return s.IsObjectNotFoundFn(err)
	}
	return errors.Is(err, s.ObjectNotFoundErr)
}

// ImageExtension returns the storage file extension for a supported image content type.
func (s *FakeStorageService) ImageExtension(contentType string) (string, error) {
	switch normalizeContentType(contentType) {
	case "image/jpeg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	default:
		return "", apperrors.NewBadRequest("unsupported image content_type")
	}
}

// NewUserObjectKey creates a user-scoped object key for storage.
func (s *FakeStorageService) NewUserObjectKey(collection string, userID uuid.UUID, ext string) string {
	return fmt.Sprintf("%s/%s/%s%s", collection, userID.String(), uuid.NewString(), ext)
}

// IsUserObjectKey reports whether objectKey belongs under a user's storage collection.
func (s *FakeStorageService) IsUserObjectKey(collection string, userID uuid.UUID, objectKey string) bool {
	return strings.HasPrefix(objectKey, collection+"/"+userID.String()+"/")
}

func (s *FakeStorageService) deleteRejectedImageUpload(ctx context.Context, objectKey string, reason error) error {
	if err := s.DeleteObject(ctx, objectKey); err != nil {
		return err
	}
	return reason
}

func (s *FakeStorageService) imageFormat(contentType string) (string, error) {
	switch normalizeContentType(contentType) {
	case "image/jpeg":
		return "jpeg", nil
	case "image/png":
		return "png", nil
	default:
		return "", apperrors.NewBadRequest("unsupported image content_type")
	}
}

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

func objectSize(object FakeStorageObject) int64 {
	if object.Size > 0 {
		return object.Size
	}
	return int64(len(object.Body))
}
