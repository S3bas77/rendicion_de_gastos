package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type GormBusinessUnitRepo struct {
	db *gorm.DB
}

func NewBusinessUnitRepo(db *gorm.DB) ports.BusinessUnitPort {
	return &GormBusinessUnitRepo{db: db}
}

func (r *GormBusinessUnitRepo) Create(bu *models.BusinessUnit) error {
	return r.db.Create(bu).Error
}

func (r *GormBusinessUnitRepo) GetByID(id int) (*models.BusinessUnit, error) {
	var bu models.BusinessUnit
	if err := r.db.First(&bu, id).Error; err != nil {
		return nil, err
	}
	return &bu, nil
}

func (r *GormBusinessUnitRepo) GetAll() ([]*models.BusinessUnit, error) {
	var units []*models.BusinessUnit
	if err := r.db.Find(&units).Error; err != nil {
		return nil, err
	}
	return units, nil
}

func (r *GormBusinessUnitRepo) Update(bu *models.BusinessUnit) error {
	businessUnit, err := r.GetByID(bu.ID)

	if err != nil {
		return err
	}
	return r.db.Model(businessUnit).Omit("date_created").Updates(bu).Error
}

func (r *GormBusinessUnitRepo) Delete(id int) error {
	return r.db.Delete(&models.BusinessUnit{}, id).Error
}
