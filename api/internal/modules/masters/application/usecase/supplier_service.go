package application

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
	"strings"
)

// SupplierService maneja la lógica de negocio relacionada con los proveedores (suppliers)
type SupplierService struct {
	repo ports.SupplierRepositoryInterface
}

// NewSupplierService crea una nueva instancia del SupplierService
func NewSupplierService(r ports.SupplierRepositoryInterface) *SupplierService {
	return &SupplierService{repo: r}
}

// Create crea un nuevo proveedor en la base de datos.
func (s *SupplierService) Create(supplier *models.Supplier) error {
	return s.repo.Create(supplier)
}

// GetByID obtiene un proveedor por su ID.
func (s *SupplierService) GetByID(id uint) (*models.Supplier, error) {
	return s.repo.GetByID(id)
}

// UpdateByID actualiza un proveedor existente por su ID.
func (s *SupplierService) UpdateByID(supplier *models.Supplier) error {
	return s.repo.UpdateByID(supplier)
}

// DeleteByID elimina un proveedor por su ID.
func (s *SupplierService) DeleteByID(id uint) error {
	return s.repo.DeleteByID(id)
}

// List obtiene todos los proveedores.
func (s *SupplierService) List(status string) ([]*models.Supplier, error) {
	return s.repo.List(status)
}

// ListAll obtiene los proveedores con filtros y paginación.
func (s *SupplierService) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) (dto.PagedResponse[models.Supplier], error) {

	//return s.repo.ListAll(ctx, filters, pagination)
	supplier, cantidad, err := s.repo.ListAll(ctx, filters, pagination)
	if err != nil {
		return dto.PagedResponse[models.Supplier]{}, fmt.Errorf("error al obtener proveedores: %w", err)
	}

	// Convertir []*models.ExpenseRequest -> []models.ExpenseRequest
	usuarios := make([]models.Supplier, len(supplier))
	for i, ptr := range supplier {
		if ptr != nil {
			usuarios[i] = *ptr
		}
	}

	return dto.PagedResponse[models.Supplier]{
		Data:         usuarios,
		TotalRecords: cantidad,
		Page:         pagination.Page,
		PageSize:     pagination.PageSize,
	}, nil
}

// GetSupplier obtiene un proveedor utilizando filtros específicos.
func (s *SupplierService) GetSupplier(ctx context.Context, filters []filter.FieldSearch) (*models.Supplier, error) {
	return s.repo.GetSupplier(ctx, filters)
}

func (s *SupplierService) ExistsByNIT(nit string) (bool, error) {
	n := strings.TrimSpace(nit)
	if n == "" {
		// puedes devolver false,nil o un error semántico; aquí devolvemos error claro
		return false, ErrInvalidNIT
	}
	return s.repo.ExistsByNIT(n)
}

var ErrInvalidNIT = fmt.Errorf("NIT vacío o inválido")