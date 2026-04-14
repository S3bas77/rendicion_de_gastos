// internal/modules/attachments/infrastructure/storage/minio_adapter.go
package storage

import (
	"context"
	"time"

	"GoTest/internal/modules/attachments/domain/port"

	"github.com/minio/minio-go/v7"
)

type MinioStore struct {
	Cli    *minio.Client
	Bucket string
}

func NewMinioStore(cli *minio.Client, bucket string) *MinioStore {
	return &MinioStore{Cli: cli, Bucket: bucket}
}

func (s *MinioStore) PresignUpload(ctx context.Context, key string, ttl time.Duration, contentType string) (port.PresignUploadOut, error) {
	u, err := s.Cli.PresignedPutObject(ctx, s.Bucket, key, ttl)
	if err != nil {
		return port.PresignUploadOut{}, err
	}

	// En minio-go v7 no se firman headers custom; indicamos al frontend que los envíe.
	headers := map[string]string{}
	if contentType != "" {
		headers["Content-Type"] = contentType
	}

	return port.PresignUploadOut{
		UploadURL:  u.String(),
		ObjectKey:  key,
		Headers:    headers,
		ExpiresSec: int(ttl.Seconds()),
	}, nil
}

func (s *MinioStore) PresignGet(ctx context.Context, key string, ttl time.Duration) (port.PresignGetOut, error) {
	u, err := s.Cli.PresignedGetObject(ctx, s.Bucket, key, ttl, nil)
	if err != nil {
		return port.PresignGetOut{}, err
	}
	return port.PresignGetOut{
		DownloadURL: u.String(),
		ExpiresSec:  int(ttl.Seconds()),
	}, nil
}

func (s *MinioStore) DeleteObject(ctx context.Context, key string) error {
	opts := minio.RemoveObjectOptions{}
	return s.Cli.RemoveObject(ctx, s.Bucket, key, opts)
}
