package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type PaymentTypeRepository struct {
	db *gorm.DB
}

func NewPaymentTypeRepo(db *gorm.DB) ports.PaymentTypePort {
	return &PaymentTypeRepository{db: db}
}

func (r *PaymentTypeRepository) Create(bu *models.PaymentType) error {
	return r.db.Create(bu).Error
}

func (r *PaymentTypeRepository) GetByID(id int) (*models.PaymentType, error) {
	var bu models.PaymentType
	if err := r.db.First(&bu, id).Error; err != nil {
		return nil, err
	}
	return &bu, nil
}

func (r *PaymentTypeRepository) GetAll() ([]*models.PaymentType, error) {
	var units []*models.PaymentType
	if err := r.db.Find(&units).Error; err != nil {
		return nil, err
	}
	return units, nil
}

func (r *PaymentTypeRepository) Update(bu *models.PaymentType) error {
	paymentType, err := r.GetByID(bu.ID)

	if err != nil {
		return err
	}
	return r.db.Model(paymentType).Omit("date_created").Updates(bu).Error
}

func (r *PaymentTypeRepository) Delete(id int) error {
	return r.db.Delete(&models.PaymentType{}, id).Error
}
