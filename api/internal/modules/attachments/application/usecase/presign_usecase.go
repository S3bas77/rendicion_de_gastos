package usecase

import (
	"context"
	"fmt"
	"mime"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"

	"GoTest/internal/modules/attachments/domain/port"
)

// Authorization es opcional: si no quieres control de permisos todavía,
// puedes dejar s.Authz = nil y los checks no se ejecutarán.
type Authorization interface {
	CanWriteToSolicitud(ctx context.Context, userID, solicitudID string) (bool, error)
	CanReadFromSolicitud(ctx context.Context, userID, solicitudID string) (bool, error)
}

type PresignService struct {
	Storage port.Storage
	Authz   Authorization // opcional
	TTL     time.Duration
}

func (s *PresignService) PresignUpload(
	ctx context.Context,
	userID, solicitudID, fileName, contentType string,
) (port.PresignUploadOut, error) {
	// Autorización opcional
	if s.Authz != nil {
		ok, err := s.Authz.CanWriteToSolicitud(ctx, userID, solicitudID)
		if err != nil {
			return port.PresignUploadOut{}, err
		}
		if !ok {
			return port.PresignUploadOut{}, fmt.Errorf("forbidden")
		}
	}

	// Key: solicitud/<id>/<uuid><ext>
	ext := strings.ToLower(path.Ext(fileName)) // ".pdf"
	key := path.Join("solicitud", solicitudID, uuid.NewString()+ext)

	// Inferir Content-Type si no viene del cliente
	if contentType == "" {
		if ext != "" {
			contentType = mime.TypeByExtension(ext)
		}
		if contentType == "" {
			contentType = "application/octet-stream"
		}
	}

	return s.Storage.PresignUpload(ctx, key, s.TTL, contentType)
}

func (s *PresignService) PresignGet(
	ctx context.Context,
	userID, solicitudID, objectKey string,
) (port.PresignGetOut, error) {
	if s.Authz != nil {
		ok, err := s.Authz.CanReadFromSolicitud(ctx, userID, solicitudID)
		if err != nil {
			return port.PresignGetOut{}, err
		}
		if !ok {
			return port.PresignGetOut{}, fmt.Errorf("forbidden")
		}
	}
	return s.Storage.PresignGet(ctx, objectKey, s.TTL)
}
