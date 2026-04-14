package ports

import "GoTest/internal/modules/adm/domain/models"

type PermisoPort interface {
	// Operaciones CRUD básicas
	Create(c *models.Permiso) error
	Update(c *models.Permiso) error
	GetAll() ([]*models.Permiso, error)
	GetByID(id uint) (*models.Permiso, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)
	// Métodos adicionales heredados
	GetPermisos(username string) ([]*models.Permiso, error)
}
