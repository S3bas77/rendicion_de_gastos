package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type positionRepository struct {
	db *gorm.DB
}

func NewPositionRepo(db *gorm.DB) ports.PositionPort {
	return &positionRepository{db: db}
}

func (r *positionRepository) Create(bu *models.Position) error {
	return r.db.Create(bu).Error
}

func (r *positionRepository) GetByID(id uint) (*models.Position, error) {
	var bu models.Position
	if err := r.db.First(&bu, id).Error; err != nil {
		return nil, err
	}
	return &bu, nil
}

func (r *positionRepository) GetAll() ([]*models.Position, error) {
	var units []*models.Position
	if err := r.db.Find(&units).Error; err != nil {
		return nil, err
	}
	return units, nil
}

func (r *positionRepository) Update(bu *models.Position) error {
	position, err := r.GetByID(bu.ID)

	if err != nil {
		return err
	}
	return r.db.Model(position).Omit("date_created").Updates(bu).Error
}

func (r *positionRepository) Delete(id uint) error {
	return r.db.Delete(&models.Position{}, id).Error
}
