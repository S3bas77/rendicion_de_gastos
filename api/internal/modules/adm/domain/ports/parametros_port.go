package ports

import "GoTest/internal/modules/adm/domain/models"

type ParametrosPort interface {
	// Operaciones CRUD básicas
	Create(p *models.Parametros) error
	Update(p *models.Parametros) error
	GetAll() ([]*models.Parametros, error)
	GetByID(id uint) (*models.Parametros, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)

	// Métodos adicionales
	GetByCodigo(codigo string) (*models.Parametros, error)  // Buscar por código único
	FindByGrupo(grupo string) ([]*models.Parametros, error) // Filtrar parámetros por grupo
}
