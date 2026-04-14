package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type CurrencyTypeRepository struct {
	db *gorm.DB
}

func NewCurrentTypeRepo(db *gorm.DB) ports.CurrentTypePort {
	return &CurrencyTypeRepository{db: db}
}

func (r *CurrencyTypeRepository) Create(bu *models.CurrencyType) error {
	return r.db.Create(bu).Error
}

func (r *CurrencyTypeRepository) GetByID(id int) (*models.CurrencyType, error) {
	var bu models.CurrencyType
	if err := r.db.First(&bu, id).Error; err != nil {
		return nil, err
	}
	return &bu, nil
}

func (r *CurrencyTypeRepository) GetAll() ([]*models.CurrencyType, error) {
	var units []*models.CurrencyType
	if err := r.db.Find(&units).Error; err != nil {
		return nil, err
	}
	return units, nil
}

func (r *CurrencyTypeRepository) Update(bu *models.CurrencyType) error {
	currency, err := r.GetByID(bu.ID)

	if err != nil {
		return err
	}
	return r.db.Model(currency).Omit("date_created").Updates(bu).Error
}

func (r *CurrencyTypeRepository) Delete(id int) error {
	return r.db.Delete(&models.CurrencyType{}, id).Error
}
