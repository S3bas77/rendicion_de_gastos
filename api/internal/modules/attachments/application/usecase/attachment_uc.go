// internal/modules/attachments/application/usecase/attachments_uc.go
package usecase

import (
	"context"
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"

	appport "GoTest/internal/modules/attachments/domain/port"
	cfgport "GoTest/internal/modules/attachments/domain/port"

	"github.com/google/uuid"
)

const (
	ParamAllowedMIMEs        = "attachments_allowed_mime_types"    // CSV, ej: "application/pdf,image/png,image/jpeg"
	ParamMaxSizeMB           = "attachments_max_size_mb"           // "10"
	ParamMaxFiles            = "attachments_max_files_per_request" // "10"
	ParamAllowedRequestTypes = "attachments_allowed_request_types" // CSV opcional, ej: "SolicitudGasto,SolicitudRendicion"
)

type Service struct {
	Store  appport.Storage
	Repo   appport.Repository
	TTL    time.Duration
	Bucket string
	Config cfgport.StringConfig
}

func NewService(store appport.Storage, repo appport.Repository, ttl time.Duration, bucket string, cfg cfgport.StringConfig) *Service {
	return &Service{Store: store, Repo: repo, TTL: ttl, Bucket: bucket, Config: cfg}
}

type PresignUploadIn struct {
	UserID      int
	SolicitudID int
	FileName    string
	ContentType string
	SizeBytes   int64
	RequestType string // <-- NUEVO
}

func (s *Service) PresignUpload(ctx context.Context, in PresignUploadIn) (appport.PresignUploadOut, error) {
	if in.SolicitudID <= 0 || strings.TrimSpace(in.FileName) == "" || strings.TrimSpace(in.ContentType) == "" {
		return appport.PresignUploadOut{}, fmt.Errorf("datos inválidos")
	}

	// Validar tipo de solicitud si hay lista permitida (sin catálogo/tabla)
	if allowed := strings.TrimSpace(s.getParam(ParamAllowedRequestTypes, "")); allowed != "" {
		if !csvContains(allowed, in.RequestType) {
			return appport.PresignUploadOut{}, fmt.Errorf("request_type no permitido: %s", in.RequestType)
		}
	}
	if strings.TrimSpace(in.RequestType) == "" {
		return appport.PresignUploadOut{}, fmt.Errorf("request_type es obligatorio")
	}

	// === Validaciones de archivo ===
	allowedCSV := s.getParam(ParamAllowedMIMEs, "application/pdf,image/png,image/jpeg")
	if !mimeAllowed(strings.ToLower(in.ContentType), allowedCSV) {
		return appport.PresignUploadOut{}, fmt.Errorf("tipo de archivo no permitido: %s", in.ContentType)
	}
	if mbStr := s.getParam(ParamMaxSizeMB, "10"); mbStr != "" {
		if maxMB, _ := strconv.Atoi(strings.TrimSpace(mbStr)); maxMB > 0 {
			if in.SizeBytes > int64(maxMB)*1024*1024 {
				return appport.PresignUploadOut{}, fmt.Errorf("el archivo excede el máximo permitido (%d MB)", maxMB)
			}
		}
	}
	if maxStr := s.getParam(ParamMaxFiles, "10"); maxStr != "" {
		if maxFiles, _ := strconv.Atoi(strings.TrimSpace(maxStr)); maxFiles > 0 {
			if cur, err := s.Repo.CountBySolicitud(ctx, in.SolicitudID); err == nil && cur >= maxFiles {
				return appport.PresignUploadOut{}, fmt.Errorf("se alcanzó el máximo de %d adjuntos para la solicitud", maxFiles)
			}
		}
	}

	// Construir object key: "solicitudes/<request_type>/<solicitud_id>/<uuid><ext>"
	ext := ""
	if i := strings.LastIndex(in.FileName, "."); i >= 0 {
		ext = in.FileName[i:]
	}
	rt := safeSegment(in.RequestType) // sanitiza para carpeta
	key := path.Join("solicitudes", rt, fmt.Sprint(in.SolicitudID), uuid.NewString()+ext)

	return s.Store.PresignUpload(ctx, key, s.TTL, in.ContentType)
}

type ConfirmIn struct {
	UserID         int
	SolicitudID    int
	ObjectKey      string
	FileName       string
	ContentType    string
	SizeBytes      int64
	ChecksumSHA256 *string
	RequestType    string // <-- NUEVO (persistir en BD)
}

func (s *Service) Confirm(ctx context.Context, in ConfirmIn) (int64, error) {
	if in.SolicitudID <= 0 || in.ObjectKey == "" || in.FileName == "" {
		return 0, fmt.Errorf("datos inválidos")
	}
	if strings.TrimSpace(in.RequestType) == "" {
		return 0, fmt.Errorf("request_type es obligatorio")
	}
	// Defensa en profundidad: validar lista permitida si existe
	if allowed := strings.TrimSpace(s.getParam(ParamAllowedRequestTypes, "")); allowed != "" {
		if !csvContains(allowed, in.RequestType) {
			return 0, fmt.Errorf("request_type no permitido: %s", in.RequestType)
		}
	}

	// Revalida cantidad
	if maxStr := s.getParam(ParamMaxFiles, "10"); maxStr != "" {
		if maxFiles, _ := strconv.Atoi(strings.TrimSpace(maxStr)); maxFiles > 0 {
			if cur, err := s.Repo.CountBySolicitud(ctx, in.SolicitudID); err == nil && cur >= maxFiles {
				return 0, fmt.Errorf("se alcanzó el máximo de %d adjuntos para la solicitud", maxFiles)
			}
		}
	}

	a := appport.Attachment{
		ExpenseRequestID: in.SolicitudID,
		ObjectKey:        in.ObjectKey,
		FileName:         in.FileName,
		ContentType:      in.ContentType,
		SizeBytes:        in.SizeBytes,
		ChecksumSHA256:   in.ChecksumSHA256,
		UploadedBy:       in.UserID,
		Status:           "ACTIVE",
		RequestType:      in.RequestType, // <-- persistimos
	}
	return s.Repo.Create(ctx, &a)
}

func (s *Service) List(ctx context.Context, solicitudID int, requestType string) ([]appport.Attachment, error) {
    return s.Repo.ListBySolicitud(ctx, solicitudID, requestType)
}

func (s *Service) PresignGet(ctx context.Context, id int64) (appport.PresignGetOut, error) {
	att, err := s.Repo.GetByID(ctx, id)
	if err != nil {
		return appport.PresignGetOut{}, err
	}
	return s.Store.PresignGet(ctx, att.ObjectKey, s.TTL)
}

func (s *Service) Delete(ctx context.Context, id int64, userID int) error {
	// 1) Traer metadatos para conocer el object key
	att, err := s.Repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// (opcional) validar ownership/roles con userID y att.UploadedBy, etc.

	// 2) Borrar en S3/MinIO (idempotente: si no existe no falla catastróficamente)
	if err := s.Store.DeleteObject(ctx, att.ObjectKey); err != nil {
		return err // si prefieres "best-effort", registra log y continúa
	}

	// 3) Borrado lógico en BD
	return s.Repo.SoftDelete(ctx, id, userID)
}

func (s *Service) getParam(key, def string) string {
	if s.Config == nil {
		return def
	}
	v, _ := s.Config.GetString(key)
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	return v
}

func mimeAllowed(ct, csv string) bool {
	ct = strings.TrimSpace(strings.ToLower(ct))
	for _, p := range strings.Split(csv, ",") {
		if strings.TrimSpace(strings.ToLower(p)) == ct {
			return true
		}
	}
	return false
}

func csvContains(csv, v string) bool {
	v = strings.TrimSpace(v)
	for _, p := range strings.Split(csv, ",") {
		if strings.EqualFold(strings.TrimSpace(p), v) {
			return true
		}
	}
	return false
}

// Solo A-Z a-z 0-9 . _ -  (sin espacios); fallback "generic"
func safeSegment(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "generic"
	}
	var out []rune
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return "generic"
	}
	return string(out)
}
