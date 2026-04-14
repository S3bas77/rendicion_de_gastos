package ports

import "GoTest/internal/modules/adm/domain/models"

type RolPort interface {
	// Operaciones CRUD básicas
	Create(c *models.Rol) error
	Update(c *models.Rol) error
	GetAll() ([]*models.Rol, error)
	GetByID(id uint) (*models.Rol, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)
	ExistsByNombre(nombre string) (bool, error)

	// Métodos adicionales heredados de UserPort
	// GetByUserName(username string) (*models.Rol, error)
	// FindByCondition(condition map[string]interface{}) ([]*models.Rol, error)
}
