// internal/modules/gastos/domain/ports/proveedor_port.go
package ports

import "GoTest/internal/modules/gastos/domain/models"

type ProveedorPort interface {
	// CRUD básico
	Create(p *models.Proveedor) error
	Update(p *models.Proveedor) error
	GetAll() ([]*models.Proveedor, error)
	GetByID(id uint) (*models.Proveedor, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)

	// Búsquedas adicionales
	GetByNIT(nit string) (*models.Proveedor, error)
	ExistsByNIT(nit string) (bool, error)
	FindByCondition(cond map[string]interface{}) ([]*models.Proveedor, error)

	// Buscar por nombre (case-insensitive, contiene: %nombre%)
	// Debe devolver todos los proveedores cuyo nombre contenga el texto, sin importar mayúsculas/minúsculas.
	FindByNombre(nombre string) ([]*models.Proveedor, error)
}
