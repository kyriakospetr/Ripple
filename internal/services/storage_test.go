package services

import (
	"Ripple/internal/config"
	"strings"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/assert"
)

func TestStorageService_PublicObjectURL(t *testing.T) {
	svc := newTestStorageService(&config.StorageConfig{
		PublicEndpoint: "storage.test/",
		Bucket:         "ripple-media",
		UseSSL:         true,
	})

	url := svc.PublicObjectURL("/posts/user/image.png")

	assert.Equal(t, "https://storage.test/ripple-media/posts/user/image.png", url)
}

func TestStorageService_PublicObjectURL_MissingConfig(t *testing.T) {
	svc := newTestStorageService(&config.StorageConfig{
		PublicEndpoint: "",
		Bucket:         "ripple-media",
	})

	assert.Empty(t, svc.PublicObjectURL("posts/user/image.png"))
}

func TestStorageService_IsObjectNotFound(t *testing.T) {
	svc := newTestStorageService(&config.StorageConfig{})

	assert.True(t, svc.IsObjectNotFound(minio.ErrorResponse{Code: "NoSuchKey"}))
	assert.True(t, svc.IsObjectNotFound(minio.ErrorResponse{Code: "NoSuchBucket"}))
	assert.True(t, svc.IsObjectNotFound(minio.ErrorResponse{Code: "NotFound"}))
	assert.False(t, svc.IsObjectNotFound(minio.ErrorResponse{Code: "AccessDenied"}))
	assert.False(t, svc.IsObjectNotFound(nil))
}

func newTestStorageService(cfg *config.StorageConfig) *StorageService {
	internalClient, err := minio.New("minio:9000", &minio.Options{
		Creds: credentials.NewStaticV4("test-access-key", "test-secret-key", ""),
	})
	if err != nil {
		panic(err)
	}

	publicEndpoint := cfg.PublicEndpoint
	if publicEndpoint == "" {
		publicEndpoint = "storage.test"
	}
	publicClient, err := minio.New(strings.TrimRight(publicEndpoint, "/"), &minio.Options{
		Creds: credentials.NewStaticV4("test-access-key", "test-secret-key", ""),
	})
	if err != nil {
		panic(err)
	}

	if cfg.AccessKey == "" {
		cfg.AccessKey = "test-access-key"
	}
	if cfg.SecretKey == "" {
		cfg.SecretKey = "test-secret-key"
	}
	return NewStorageService(internalClient, publicClient, cfg)
}
