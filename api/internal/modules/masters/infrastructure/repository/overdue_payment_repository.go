package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type OverduePaymentRepository struct {
	db *gorm.DB
}

func NewOverduePaymentRepo(db *gorm.DB) ports.OverduePaymentPort {
	return &OverduePaymentRepository{db: db}
}

func (r *OverduePaymentRepository) Create(bu *models.OverduePayment) error {
	return r.db.Create(bu).Error
}

func (r *OverduePaymentRepository) GetByID(id int) (*models.OverduePayment, error) {
	var bu models.OverduePayment
	if err := r.db.First(&bu, id).Error; err != nil {
		return nil, err
	}
	return &bu, nil
}

func (r *OverduePaymentRepository) GetAll() ([]*models.OverduePayment, error) {
	var units []*models.OverduePayment
	if err := r.db.Find(&units).Error; err != nil {
		return nil, err
	}
	return units, nil
}

func (r *OverduePaymentRepository) Update(bu *models.OverduePayment) error {
	overduePayment, err := r.GetByID(bu.ID)

	if err != nil {
		return err
	}
	return r.db.Model(overduePayment).Omit("date_created").Updates(bu).Error
}

func (r *OverduePaymentRepository) Delete(id int) error {
	return r.db.Delete(&models.OverduePayment{}, id).Error
}
