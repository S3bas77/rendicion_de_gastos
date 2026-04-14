package ports

import "GoTest/internal/modules/gastos/domain/models"

type RendicionDetallePort interface {
	// CRUD básico
	Create(d *models.RendicionDetalle) error
	Update(d *models.RendicionDetalle) error
	GetAll() ([]*models.RendicionDetalle, error)
	GetByID(id uint) (*models.RendicionDetalle, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)

	// Búsquedas adicionales
	GetByRendicionCabeceraID(cabeceraID uint) ([]*models.RendicionDetalle, error)
	FindByCondition(cond map[string]interface{}) ([]*models.RendicionDetalle, error)
	ListByUserCreated(user string) ([]*models.RendicionDetalle, error)

	// 🔹 Nuevos métodos con parent_tipo
	ListByParentTipo(parentTipo string) ([]*models.RendicionDetalle, error)
	ListByUserAndParent(user, parentTipo string) ([]*models.RendicionDetalle, error)
}
