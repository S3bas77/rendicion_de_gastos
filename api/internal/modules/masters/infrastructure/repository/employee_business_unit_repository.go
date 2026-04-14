package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type employeeBusinessUnitRepository struct {
	db *gorm.DB
}

// Constructor: retorna una implementación concreta del repositorio
func NewEmployeeBusinessUnitRepository(db *gorm.DB) ports.EmployeeBusinessUnitPort {
	return &employeeBusinessUnitRepository{db: db}
}

// Create inserta un nuevo registro en la tabla
func (r *employeeBusinessUnitRepository) Create(model *models.EmployeeBusinessUnit) error {
	return r.db.Create(model).Error
}

// UpdateByID modifica un registro existente por ID
func (r *employeeBusinessUnitRepository) UpdateByID(model *models.EmployeeBusinessUnit) error {
	empBusinesUnit, err := r.GetByID(uint(model.ID))
	if err != nil {
		return err
	}
	return  r.db.Model(empBusinesUnit).Updates(model).Error
}

// DeleteByID elimina un registro por ID
func (r *employeeBusinessUnitRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.EmployeeBusinessUnit{}, id).Error
}

// GetByID obtiene un registro por ID
func (r *employeeBusinessUnitRepository) GetByID(id uint) (*models.EmployeeBusinessUnit, error) {
	var model models.EmployeeBusinessUnit
	if err := r.db.First(&model, id).Error; err != nil {
		return nil, err
	}
	return &model, nil
}

// List retorna todos los registros
func (r *employeeBusinessUnitRepository) List() ([]models.EmployeeBusinessUnit, error) {
	var list []models.EmployeeBusinessUnit
	err := r.db.Find(&list).Error
	return list, err
}
