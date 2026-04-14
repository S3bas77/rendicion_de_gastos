package ports

import (
	"GoTest/internal/modules/masters/domain/models" // Asegúrate de reemplazar con la ruta correcta de tu proyecto
	"GoTest/internal/utils/filter"
	"context"
)

// SupplierRepositoryInterface define los métodos que estarán disponibles para interactuar con la tabla suppliers.
type SupplierRepositoryInterface interface {
	// Métodos para interactuar con proveedores
	Create(s *models.Supplier) error
	GetByID(id uint) (*models.Supplier, error)
	UpdateByID(s *models.Supplier) error
	DeleteByID(id uint) error
	List(status string) ([]*models.Supplier, error)
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.Supplier, int64, error)
	GetSupplier(ctx context.Context, filters []filter.FieldSearch) (*models.Supplier, error)
    
	ExistsByNIT(nit string) (bool, error)
}
