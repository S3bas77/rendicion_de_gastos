package authx

import (
	"context"
	"encoding/json"
	"errors"

	"gorm.io/gorm"
)

type Repo struct{ db *gorm.DB }

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

// ---- cifrado / descifrado ----
func (r *Repo) encryptFields(src *AuthSource) error {
	// HeadersRaw / BodyRaw deben venir como JSON en claro (string).
	if src.HeadersRaw != nil && *src.HeadersRaw != "" && !isEncrypted(*src.HeadersRaw) {
		ct, err := EncryptBytes([]byte(*src.HeadersRaw))
		if err != nil {
			return err
		}
		src.HeadersRaw = &ct
	}
	if src.BodyRaw != nil && *src.BodyRaw != "" && !isEncrypted(*src.BodyRaw) {
		ct, err := EncryptBytes([]byte(*src.BodyRaw))
		if err != nil {
			return err
		}
		src.BodyRaw = &ct
	}
	return nil
}

func (r *Repo) decryptIntoDerived(src *AuthSource) {
	// cipher → JSONB (ignora errores de descifrado/parseo)
	if src.HeadersRaw != nil && *src.HeadersRaw != "" {
		if b, err := DecryptString(*src.HeadersRaw); err == nil && len(b) > 0 {
			var m JSONB
			if json.Unmarshal(b, &m) == nil {
				src.Headers = m
			}
		}
	}
	if src.BodyRaw != nil && *src.BodyRaw != "" {
		if b, err := DecryptString(*src.BodyRaw); err == nil && len(b) > 0 {
			var m JSONB
			if json.Unmarshal(b, &m) == nil {
				src.Body = m
			}
		}
	}
}

// ---- queries ----
func (r *Repo) GetSourceByID(id int64) (*AuthSource, error) {
	var src AuthSource
	if err := r.db.First(&src, id).Error; err != nil {
		return nil, err
	}
	r.decryptIntoDerived(&src)
	return &src, nil
}

func (r *Repo) GetSourceByName(name string) (*AuthSource, error) {
	var src AuthSource
	if err := r.db.Where("name = ?", name).First(&src).Error; err != nil {
		return nil, err
	}
	r.decryptIntoDerived(&src)
	return &src, nil
}

func (r *Repo) ListSources(ctx context.Context, q string, page, pageSize int) ([]AuthSource, int64, error) {
	var list []AuthSource
	var total int64
	tx := r.db.WithContext(ctx).Model(&AuthSource{})
	if q != "" {
		tx = tx.Where("name ILIKE ? OR type ILIKE ? OR url ILIKE ?", "%"+q+"%", "%"+q+"%", "%"+q+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	if err := tx.Order("id DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	for i := range list {
		r.decryptIntoDerived(&list[i])
	}
	return list, total, nil
}

// ---- mutaciones (cifran antes de persistir) ----
func (r *Repo) CreateSource(ctx context.Context, src *AuthSource) error {
	if err := r.encryptFields(src); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Create(src).Error
}

func (r *Repo) UpdateSource(ctx context.Context, src *AuthSource) error {
	if src.ID == 0 {
		return errors.New("id requerido")
	}
	if err := r.encryptFields(src); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&AuthSource{}).
		Where("id = ?", src.ID).
		Updates(map[string]any{
			"name": src.Name, "type": src.Type, "url": src.URL,
			"method": src.Method, "path": src.Path,
			"headers": src.HeadersRaw, "body": src.BodyRaw,
			"cookie_name": src.CookieName, "token_field": src.TokenField,
			"expires_in_seconds":   src.ExpiresInSeconds,
			"tls_insecure":         src.TLSInsecure,
			"default_content_type": src.DefaultContentType,
		}).Error
}

func (r *Repo) DeleteSource(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&AuthSource{}, id).Error
}

// Log simple
func (r *Repo) Log(sourceID int64, status *int, body *string, errMsg *string) {
	_ = r.db.Create(&AuthLog{
		SourceID:     &sourceID,
		StatusCode:   status,
		ResponseBody: body,
		ErrorMessage: errMsg,
	}).Error
}

// Backfill opcional: re-cifrar filas en claro
func (r *Repo) ReencryptAll(ctx context.Context) (int64, error) {
	type row struct {
		ID      int64
		Headers *string `gorm:"column:headers"`
		Body    *string `gorm:"column:body"`
	}
	var rows []row
	if err := r.db.WithContext(ctx).Table("auth_sources").
		Select("id, headers, body").Find(&rows).Error; err != nil {
		return 0, err
	}
	var updated int64
	for _, rw := range rows {
		updates := map[string]any{}
		if rw.Headers != nil && *rw.Headers != "" && !isEncrypted(*rw.Headers) {
			if ct, err := EncryptBytes([]byte(*rw.Headers)); err == nil {
				updates["headers"] = ct
			} else {
				return updated, err
			}
		}
		if rw.Body != nil && *rw.Body != "" && !isEncrypted(*rw.Body) {
			if ct, err := EncryptBytes([]byte(*rw.Body)); err == nil {
				updates["body"] = ct
			} else {
				return updated, err
			}
		}
		if len(updates) > 0 {
			if err := r.db.WithContext(ctx).Table("auth_sources").
				Where("id = ?", rw.ID).Updates(updates).Error; err != nil {
				return updated, err
			}
			updated++
		}
	}
	return updated, nil
}
