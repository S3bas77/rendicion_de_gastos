package ports

import "GoTest/internal/modules/adm/domain/models"

type GrupoRolPort interface {
	// Operaciones CRUD básicas
	Create(c *models.GrupoRol) error
	Update(c *models.GrupoRol) error
	GetAll() ([]*models.GrupoRol, error)
	GetByID(id uint) (*models.GrupoRol, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)

	// Métodos adicionales heredados de UserPort
	GetByGrupoID(id uint) ([]*models.GrupoRol, error)
	DeleteByGrupoID(id uint) error
	ExistsByRolID(rolID uint) (bool, error)
}
