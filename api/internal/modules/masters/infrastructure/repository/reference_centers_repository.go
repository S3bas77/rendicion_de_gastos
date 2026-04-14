// internal/modules/masters/infrastructure/repository/reference_centers_repository.go
package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"context"

	"gorm.io/gorm"
)

type ReferenceCentersRepository struct {
	base BaseRepository[models.ReferenceCenter]
	db   *gorm.DB
}

func NewReferenceCentersRepo(db *gorm.DB) ports.ReferenceCentersPort {
	return &ReferenceCentersRepository{
		base: *NewBaseRepository[models.ReferenceCenter](db),
		db:   db,
	}
}

func (r *ReferenceCentersRepository) Create(rc *models.ReferenceCenter) error {
	return r.db.Create(rc).Error
}

func (r *ReferenceCentersRepository) GetByID(id int) (*models.ReferenceCenter, error) {
	var rc models.ReferenceCenter
	if err := r.db.First(&rc, id).Error; err != nil {
		return nil, err
	}
	return &rc, nil
}

func (r *ReferenceCentersRepository) GetAll() ([]*models.ReferenceCenter, error) {
	var centers []*models.ReferenceCenter
	if err := r.db.Find(&centers).Error; err != nil {
		return nil, err
	}
	return centers, nil
}

func (r *ReferenceCentersRepository) Update(rc *models.ReferenceCenter) error {
	current, err := r.GetByID(rc.ID)
	if err != nil {
		return err
	}
	return r.db.Model(current).Omit("date_created").Updates(rc).Error
}

func (r *ReferenceCentersRepository) Delete(id int) error {
	return r.db.Delete(&models.ReferenceCenter{}, id).Error
}

func (r *ReferenceCentersRepository) GetByCode(ctx context.Context, code string) (*models.ReferenceCenter, error) {
	var rc models.ReferenceCenter
	err := r.db.WithContext(ctx).
		Where("center_code = ? AND status = ?", code, "A").
		First(&rc).Error
	if err != nil {
		return nil, err
	}
	return &rc, nil
}
