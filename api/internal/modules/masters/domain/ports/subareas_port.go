package ports

import "GoTest/internal/modules/masters/domain/models"

type SubareasPort interface {
	Create(bu *models.Subarea) error
	GetByID(id int) (*models.Subarea, error)
	GetAll() ([]*models.Subarea, error)
	Update(bu *models.Subarea) error
	Delete(id int) error
	GetAllByAreaID(idArea int) ([]*models.Subarea, error)

	GetIdSubaraSapByIdSubareaTM(idSubareaTM string) (*models.Subarea, error)
}
