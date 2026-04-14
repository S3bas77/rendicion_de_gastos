// internal/modules/attachments/domain/port/repository.go
package port

import (
	"context"
	"time"
)

// Entidad de dominio (sin dependencias de ORM)
type Attachment struct {
	ID               int64     `json:"id"`
	ExpenseRequestID int       `json:"expense_request_id"`
	ObjectKey        string    `json:"object_key"`
	FileName         string    `json:"file_name"`
	ContentType      string    `json:"content_type"`
	SizeBytes        int64     `json:"size_bytes"`
	ChecksumSHA256   *string   `json:"checksum_sha256,omitempty"`
	UploadedBy       int       `json:"uploaded_by"`
	Status           string    `json:"status"` // "ACTIVE" / "DELETED"
	UploadedAt       time.Time `json:"uploaded_at"`
	RequestType      string
}

// Repository define las operaciones de persistencia
// que el caso de uso necesita. No filtra por usuario aquí;
// la autorización se maneja en el caso de uso.
type Repository interface {
	// Crea el registro y retorna el ID generado.
	Create(ctx context.Context, a *Attachment) (int64, error)

	// Lista los adjuntos activos de una solicitud.
	ListBySolicitud(ctx context.Context, solicitudID int, requestType string) ([]Attachment, error)

	// Obtiene un adjunto por su ID (solo si está ACTIVE).
	GetByID(ctx context.Context, id int64) (*Attachment, error)

	// Soft delete (marca como DELETED).
	SoftDelete(ctx context.Context, id int64, userID int) error

	CountBySolicitud(ctx context.Context, solicitudID int) (int, error)
}
