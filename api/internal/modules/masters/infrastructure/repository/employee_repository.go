package persistence

import (
		"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils/filter"
	"context"
	"errors"
	"fmt"
	"log"

	"gorm.io/gorm"
)

type employeeRepository struct {
	base BaseRepository[models.Employee]
	db   *gorm.DB
}

// Constructor: retorna una implementación concreta del repositorio
func NewEmployeeRepository(db *gorm.DB) ports.EmployeePort {

	return &employeeRepository{
		base: *NewBaseRepository[models.Employee](db),
		db:   db}
}

// Create inserta un nuevo registro en la tabla
func (r *employeeRepository) Create(bp *models.Employee) error {
	return r.db.Create(bp).Error
}

// UpdateByID modifica un registro existente por ID
func (r *employeeRepository) UpdateByID(bp *models.Employee) error {
	if bp.ID == 0 {
		return errors.New("id is required for update")
	}

	return r.db.Model(&models.Employee{}).
		Where("id = ?", bp.ID).
		Updates(bp).Error
}

// DeleteByID elimina un registro por ID
func (r *employeeRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.Employee{}, id).Error
}

// GetByID obtiene un registro por ID
func (r *employeeRepository) GetByID(id uint) (*models.Employee, error) {
	var bp models.Employee
	if err := r.db.Preload("BusinessUnit").Preload("Manager").First(&bp, id).Error; err != nil {
		return nil, err
	}
	return &bp, nil
}

// GetByCode retorna un registro por employee_code
func (r *employeeRepository) GetByCode(code string) (*models.Employee, error) {
	var bp models.Employee
	if err := r.db.First(&bp, "employee_sap_id = ?", code).Error; err != nil {
		return nil, err
	}
	return &bp, nil
}

// List retorna todos los registros
func (r *employeeRepository) List(status string) ([]models.Employee, error) {
	var list []models.Employee
	var err error
	if status == "" {
		err = r.db.Preload("BusinessUnit").Preload("Manager").Find(&list).Error
	} else {
		err = r.db.Preload("BusinessUnit").Preload("Manager").Where("status = ?", status).Find(&list).Error
	}
	return list, err
}

func (r *employeeRepository) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.Employee, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Employee{})
	// Preloads normales
	query = query.
		Preload("BusinessUnit").Preload("Manager")
	// Aplicás el mismo flow de filtros + paginación
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)
}

func (r *employeeRepository) GetEmpleado(ctx context.Context, filters []filter.FieldSearch) (*models.Employee, error) {
	query := r.db.WithContext(ctx).Model(&models.Employee{})
	// Preloads normales
	query = query.
		Preload("BusinessUnit").Preload("Manager") // Aplicás el mismo flow de filtros + paginación
	lista, total, err := r.base.ListAllWithQuery(ctx, query, filters, filter.Pagination{Page: 1, PageSize: 1, SortBy: "date_created", SortDesc: true})
	if err != nil {
		return nil, fmt.Errorf("GetEmpleado listar: %w", err)
	}
	if len(lista) == 0 {
		return nil, fmt.Errorf("GetEmpleado no encontrado: %v", filters)
	}

	log.Printf("GetEmpleado total coincidentes: %d", total)
	return lista[0], nil
}
