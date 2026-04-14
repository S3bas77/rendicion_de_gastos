package ports

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

type UsuarioPort interface {
	// Operaciones CRUD básicas
	Create(c *models.Usuario) error
	Update(c *models.Usuario) error
	UpdatePassword(c *models.Usuario) error
	GetAll() ([]*models.Usuario, error)
	GetByID(id uint) (*models.Usuario, error)
	GetDTOByEmail(email string) (*dto.UsuarioDTO, error)
	Delete(id uint) error
	GetByEmail(email string) (*models.Usuario, error)

	// Métodos adicionales heredados de UserPort
	GetByUserName(username string) (*models.Usuario, error)
	FindByCondition(condition map[string]interface{}) ([]*models.Usuario, error)
	Exists(id uint) (bool, error)
	GetUsuario(ctx context.Context, filters []filter.FieldSearch) (*models.Usuario, error)
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.Usuario, int64, error)

	GetUsuariosPorGrupo(grupoID int, businessUnitID int) ([]*models.Usuario, error)
	GetUsuarioPorGrupo(usuarioID int, grupoID int) (*models.Usuario, error)
	SetPassword(userID int, hashed string, mustChange bool) error

	// NUEVOS
	GetBySapCode(code string) (*models.Usuario, error)
	ExistsBySapCode(code string, excludeID uint) (bool, error)
	ExistsByUserCodeSap(code string, excludeID uint) (bool, error) // Verificar si existe un código SAP, excluyendo un ID
}
