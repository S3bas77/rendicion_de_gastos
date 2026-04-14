package ports

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
)

type UsuarioGrupoPort interface {
	// Operaciones CRUD básicas
	Create(c *models.UsuarioGrupo) error
	Update(c *models.UsuarioGrupo) error
	GetAll() ([]*models.UsuarioGrupo, error)
	GetByID(id uint) (*models.UsuarioGrupo, error)
	Delete(id uint) error

	// Métodos adicionales heredados de UserPort
	GetByUserID(id uint, preload bool) ([]*models.UsuarioGrupo, error)
	DeleteByUserID(id uint) error
	FindByCondition(condition map[string]interface{}) ([]*models.UsuarioGrupo, error)
	Exists(id uint) (bool, error)
	GetUsuarioConMenosAsignaciones(grupoID uint) (*dto.UsuarioAsignaciones, error)

	GetByUserAndGroup(userID, groupID uint, preload bool) (*models.UsuarioGrupo, error)
}
