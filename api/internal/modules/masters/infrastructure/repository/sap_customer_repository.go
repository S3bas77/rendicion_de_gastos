package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
	"log"

	"gorm.io/gorm"
)

type SapCustomerRepository struct {
	db   *gorm.DB
	base BaseRepository[models.SapCustomer]
}

func NewSapCustomerRepository(db *gorm.DB) *SapCustomerRepository {
	return &SapCustomerRepository{
		base: *NewBaseRepository[models.SapCustomer](db),
		db:   db}
}

func (r *SapCustomerRepository) Create(c *models.SapCustomer) error {
	return r.db.Create(c).Error
}

func (r *SapCustomerRepository) GetByID(id uint) (*models.SapCustomer, error) {
	var customer models.SapCustomer
	err := r.db.First(&customer, id).Error
	return &customer, err
}

func (r *SapCustomerRepository) UpdateByID(c *models.SapCustomer) error {
	return r.db.Model(&models.SapCustomer{}).Where("id = ?", c.ID).Updates(c).Error
}

func (r *SapCustomerRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.SapCustomer{}, id).Error
}

func (r *SapCustomerRepository) List(status string) ([]*models.SapCustomer, error) {
	var list []*models.SapCustomer
	var err error
	if status == "" {
		err = r.db.Preload("BusinessUnit").Find(&list).Error
	} else {
		err = r.db.Preload("BusinessUnit").Where("status = ?", status).Find(&list).Error
	}

	return list, err
}

func (r *SapCustomerRepository) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.SapCustomer, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.SapCustomer{})
	// Preloads normales
	// Aplicás el mismo flow de filtros + paginación
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)

}

func (r *SapCustomerRepository) GetCustomer(ctx context.Context, filters []filter.FieldSearch) (*models.SapCustomer, error) {
	query := r.db.WithContext(ctx).Model(&models.SapCustomer{})
	// Preloads normales
	// Aplicás el mismo flow de filtros + paginación
	lista, total, err := r.base.ListAllWithQuery(ctx, query, filters, filter.Pagination{Page: 1, PageSize: 1, SortBy: "date_created", SortDesc: true})
	if err != nil {
		return nil, fmt.Errorf("GetCustomer listar: %w", err)
	}
	if len(lista) == 0 {
		return nil, fmt.Errorf("GetCustomer no encontrado: %v", filters)
	}

	log.Printf("GetCustomer total coincidentes: %d", total)
	return lista[0], nil

}
