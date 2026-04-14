package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"context"

	"gorm.io/gorm"
)

type RegionalesRepository struct {
	base BaseRepository[models.Regional]
	db *gorm.DB
}


func NewRegionalesRepo(db *gorm.DB) ports.RegionalesPort {
	return &RegionalesRepository{
		base: *NewBaseRepository[models.Regional](db),
		db: db,
	}
}

func (r *RegionalesRepository) Create(bu *models.Regional) error {
	return r.db.Create(bu).Error
}

func (r *RegionalesRepository) GetByID(id int) (*models.Regional, error) {
	var bu models.Regional
	if err := r.db.First(&bu, id).Error; err != nil {
		return nil, err
	}
	return &bu, nil
}

func (r *RegionalesRepository) GetAll() ([]*models.Regional, error) {
	var units []*models.Regional
	if err := r.db.Find(&units).Error; err != nil {
		return nil, err
	}
	return units, nil
}

func (r *RegionalesRepository) Update(bu *models.Regional) error {
	region, err := r.GetByID(bu.ID)

	if err != nil {
		return err
	}
	return r.db.Model(region).Omit("date_created").Updates(bu).Error
}

func (r *RegionalesRepository) Delete(id int) error {
	return r.db.Delete(&models.Regional{}, id).Error
}

// GetByURegional implements ports.RegionalesPort.
func (r *RegionalesRepository) GetByURegional(ctx context.Context, uRegional string) (*models.Regional, error) {
	var regional models.Regional
	err := r.db.WithContext(ctx).Where("name = ? AND status = ?", uRegional, "A").
		First(&regional).Error

	if err != nil {
		return nil, err
	}

	return &regional, nil
}
