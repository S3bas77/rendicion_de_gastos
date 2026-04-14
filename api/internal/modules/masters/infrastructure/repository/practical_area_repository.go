package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type PracticalAreaRepository struct {
	db *gorm.DB
}

func NewPracticalAreaRepo(db *gorm.DB) ports.PracticalAreaPort {
	return &PracticalAreaRepository{db: db}
}

func (r *PracticalAreaRepository) Create(bu *models.PracticalArea) error {
	return r.db.Create(bu).Error
}

func (r *PracticalAreaRepository) GetByID(id int) (*models.PracticalArea, error) {
	var bu models.PracticalArea
	if err := r.db.First(&bu, id).Error; err != nil {
		return nil, err
	}
	return &bu, nil
}

func (r *PracticalAreaRepository) GetAll() ([]*models.PracticalArea, error) {
	var units []*models.PracticalArea
	if err := r.db.Find(&units).Error; err != nil {
		return nil, err
	}
	return units, nil
}

func (r *PracticalAreaRepository) Update(bu *models.PracticalArea) error {
	practicalArea, err := r.GetByID(bu.ID)

	if err != nil {
		return err
	}
	return r.db.Model(practicalArea).Omit("date_created").Updates(bu).Error
}

func (r *PracticalAreaRepository) Delete(id int) error {
	return r.db.Delete(&models.PracticalArea{}, id).Error
}