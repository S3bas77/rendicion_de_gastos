// internal/modules/attachments/infrastructure/repository/pg_repo.go
package repository

import (
	"context"
	"time"

	"GoTest/internal/modules/attachments/domain/port"

	"gorm.io/gorm"
)

// -----------------------------
// Modelo GORM y mapeos
// -----------------------------

type attachmentModel struct {
	ID               int64     `gorm:"primaryKey;column:id"`
	ExpenseRequestID int       `gorm:"column:expense_request_id"`
	ObjectKey        string    `gorm:"column:object_key"`
	FileName         string    `gorm:"column:file_name"`
	ContentType      string    `gorm:"column:content_type"`
	SizeBytes        int64     `gorm:"column:size_bytes"`
	ChecksumSHA256   *string   `gorm:"column:checksum_sha256"`
	UploadedBy       int       `gorm:"column:uploaded_by"`
	Status           string    `gorm:"column:status"`
	UploadedAt       time.Time `gorm:"column:uploaded_at"`
	RequestType      string    `gorm:"column:request_type"` // <-- NUEVO // si tu tabla lo tiene con default now()
}

func (attachmentModel) TableName() string { return "public.expense_request_attachments" }

func toModel(a *port.Attachment) *attachmentModel {
	if a == nil {
		return nil
	}
	return &attachmentModel{
		ID:               a.ID,
		ExpenseRequestID: a.ExpenseRequestID,
		ObjectKey:        a.ObjectKey,
		FileName:         a.FileName,
		ContentType:      a.ContentType,
		SizeBytes:        a.SizeBytes,
		ChecksumSHA256:   a.ChecksumSHA256,
		UploadedBy:       a.UploadedBy,
		Status:           a.Status,
		UploadedAt:       a.UploadedAt,
		RequestType:      a.RequestType,
	}
}

func fromModel(m *attachmentModel) port.Attachment {
	return port.Attachment{
		ID:               m.ID,
		ExpenseRequestID: m.ExpenseRequestID,
		ObjectKey:        m.ObjectKey,
		FileName:         m.FileName,
		ContentType:      m.ContentType,
		SizeBytes:        m.SizeBytes,
		ChecksumSHA256:   m.ChecksumSHA256,
		UploadedBy:       m.UploadedBy,
		Status:           m.Status,
		UploadedAt:       m.UploadedAt,
		RequestType:      m.RequestType,
	}
}

// -----------------------------
// Repo GORM
// -----------------------------

type PGRepo struct{ db *gorm.DB }

func NewPGRepo(db *gorm.DB) *PGRepo { return &PGRepo{db: db} }

func (r *PGRepo) Create(ctx context.Context, a *port.Attachment) (int64, error) {
	m := toModel(a)
	if m.Status == "" {
		m.Status = "ACTIVE"
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return 0, err
	}
	a.ID = m.ID // reflejamos el id generado
	return m.ID, nil
}

func (r *PGRepo) ListBySolicitud(ctx context.Context, solicitudID int, requestType string) ([]port.Attachment, error) {
    var rows []attachmentModel

    query := r.db.WithContext(ctx).
        Select("id", "expense_request_id", "object_key", "file_name", "content_type",
            "size_bytes", "checksum_sha256", "uploaded_by", "status", "uploaded_at", "request_type").
        Where("expense_request_id = ? AND status = 'ACTIVE'", solicitudID).
        Order("uploaded_at DESC")

    if requestType != "" {
        query = query.Where("request_type = ?", requestType) // <- ✅ filtra solo si llega
    }

    if err := query.Find(&rows).Error; err != nil {
        return nil, err
    }

    out := make([]port.Attachment, 0, len(rows))
    for i := range rows {
        out = append(out, fromModel(&rows[i]))
    }
    return out, nil
}

func (r *PGRepo) GetByID(ctx context.Context, id int64) (*port.Attachment, error) {
	var m attachmentModel
	if err := r.db.WithContext(ctx).
		Select("id", "expense_request_id", "object_key", "file_name", "content_type",
			"size_bytes", "checksum_sha256", "uploaded_by", "status", "uploaded_at", "request_type").
		Where("id = ? AND status = 'ACTIVE'", id).
		First(&m).Error; err != nil {
		return nil, err
	}
	a := fromModel(&m)
	return &a, nil
}

func (r *PGRepo) SoftDelete(ctx context.Context, id int64, userID int) error {
	return r.db.WithContext(ctx).
		Model(&attachmentModel{}).
		Where("id = ?", id).
		Update("status", "DELETED").Error
}

func (r *PGRepo) CountBySolicitud(ctx context.Context, solicitudID int) (int, error) {
	var n int64
	err := r.db.WithContext(ctx).
		Model(&attachmentModel{}).
		Where("expense_request_id = ? AND status = 'ACTIVE'", solicitudID).
		Count(&n).Error
	return int(n), err
}
