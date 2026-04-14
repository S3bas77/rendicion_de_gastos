package ports

import "GoTest/internal/modules/masters/domain/models"

type PositionPort interface {
	Create(bu *models.Position) error
	GetByID(id uint) (*models.Position, error)
	GetAll() ([]*models.Position, error)
	Update(bu *models.Position) error
	Delete(id uint) error
}
