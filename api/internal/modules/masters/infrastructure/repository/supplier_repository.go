package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
	"log"

	"gorm.io/gorm"
)

type SupplierRepository struct {
	db   *gorm.DB
	base *BaseRepository[models.Supplier]
}

func NewSupplierRepository(db *gorm.DB) *SupplierRepository {
	return &SupplierRepository{
		base: NewBaseRepository[models.Supplier](db),
		db:   db,
	}
}

func (r *SupplierRepository) Create(s *models.Supplier) error {
	return r.db.Create(s).Error
}

func (r *SupplierRepository) GetByID(id uint) (*models.Supplier, error) {
	var supplier models.Supplier
	err := r.db.First(&supplier, id).Error
	return &supplier, err
}

func (r *SupplierRepository) UpdateByID(s *models.Supplier) error {
	// Primero, obtenemos el proveedor para asegurarnos de que existe
	var existingSupplier models.Supplier
	if err := r.db.First(&existingSupplier, s.ID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("proveedor con ID %d no encontrado", s.ID)
		}
		return err
	}

	// Si el proveedor existe, realizamos la actualización
	return r.db.Model(&models.Supplier{}).Where("id = ?", s.ID).Updates(s).Error
}

func (r *SupplierRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.Supplier{}, id).Error
}

func (r *SupplierRepository) List(status string) ([]*models.Supplier, error) {
	var list []*models.Supplier
	var err error
	if status == "" {
		err = r.db.Preload("BusinessUnit").Find(&list).Error
	} else {
		err = r.db.Preload("BusinessUnit").Where("status = ?", status).Find(&list).Error
	}

	return list, err
}

func (r *SupplierRepository) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.Supplier, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Supplier{})
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)
}

func (r *SupplierRepository) GetSupplier(ctx context.Context, filters []filter.FieldSearch) (*models.Supplier, error) {
	query := r.db.WithContext(ctx).Model(&models.Supplier{})
	query.Preload("BusinessUnit")
	lista, total, err := r.base.ListAllWithQuery(ctx, query, filters, filter.Pagination{Page: 1, PageSize: 1, SortBy: "date_created", SortDesc: true})
	if err != nil {
		return nil, fmt.Errorf("GetSupplier listar: %w", err)
	}
	if len(lista) == 0 {
		return nil, fmt.Errorf("GetSupplier no encontrado: %v", filters)
	}

	log.Printf("GetSupplier total coincidentes: %d", total)
	return lista[0], nil
}

func (r *SupplierRepository) ExistsByNIT(nit string) (bool, error) {
	var count int64
	if err := r.db.
		Model(&models.Supplier{}).
		Where("supplier_nit = ?", nit).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}