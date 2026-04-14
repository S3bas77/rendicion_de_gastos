package port

import (
	"context"
	"time"
)

type PresignUploadOut struct {
	UploadURL  string            `json:"upload_url"`
	ObjectKey  string            `json:"object_key"`
	Headers    map[string]string `json:"headers,omitempty"`
	ExpiresSec int               `json:"expires_sec"`
}

type PresignGetOut struct {
	DownloadURL string `json:"download_url"`
	ExpiresSec  int    `json:"expires_sec"`
}

type Storage interface {
	// <- nota el contentType
	PresignUpload(ctx context.Context, key string, ttl time.Duration, contentType string) (PresignUploadOut, error)
	PresignGet(ctx context.Context, key string, ttl time.Duration) (PresignGetOut, error)
	DeleteObject(ctx context.Context, key string) error
}

type StringConfig interface {
	GetString(key string) (string, error)
}
