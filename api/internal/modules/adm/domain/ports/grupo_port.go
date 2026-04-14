package ports

import "GoTest/internal/modules/adm/domain/models"

type GrupoPort interface {
	// Operaciones CRUD básicas
	Create(c *models.Grupo) error
	Update(c *models.Grupo) error
	GetAll() ([]*models.Grupo, error)
	GetByID(id uint) (*models.Grupo, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)

	GetByName(name string) (*models.Grupo, error)
	ExistsByNombre(nombre string) (bool, error)

	// Métodos adicionales heredados de UserPort
	// GetByUserName(username string) (*models.Rol, error)
	// FindByCondition(condition map[string]interface{}) ([]*models.Rol, error)
}
