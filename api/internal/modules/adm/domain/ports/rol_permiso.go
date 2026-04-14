package ports

import "GoTest/internal/modules/adm/domain/models"

type RolPermisoPort interface {
	// Operaciones CRUD básicas
	Create(c *models.RolPermiso) error
	Update(c *models.RolPermiso) error
	GetAll() ([]*models.RolPermiso, error)
	GetByID(id uint) (*models.RolPermiso, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)

	// Métodos adicionales heredados de
	GetByRolID(id uint) ([]*models.RolPermiso, error)
	DeleteByRolID(id uint) error
}
