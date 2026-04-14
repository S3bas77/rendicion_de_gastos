// internal/modules/gastos/infrastructure/repository/proveedor_repository.go
package repository

import (
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/modules/gastos/domain/ports"

	"gorm.io/gorm"
)

// Alias para acortar
type modelProveedor = models.Proveedor

type proveedorRepository struct {
	db *gorm.DB
}

func NewProveedorRepository(db *gorm.DB) ports.ProveedorPort {
	return &proveedorRepository{db: db}
}

// CRUD básico
func (r *proveedorRepository) Create(obj *modelProveedor) error {
	return r.db.Create(obj).Error
}

func (r *proveedorRepository) Update(obj *modelProveedor) error {
	return r.db.Save(obj).Error
}

func (r *proveedorRepository) GetAll() ([]*modelProveedor, error) {
	var lista []*modelProveedor
	if err := r.db.Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *proveedorRepository) GetByID(id uint) (*modelProveedor, error) {
	var obj modelProveedor
	if err := r.db.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *proveedorRepository) Delete(id uint) error {
	return r.db.Delete(&modelProveedor{}, id).Error
}

func (r *proveedorRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelProveedor{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Búsquedas adicionales
func (r *proveedorRepository) GetByNIT(nit string) (*modelProveedor, error) {
	var obj modelProveedor
	if err := r.db.Where("nit = ?", nit).First(&obj).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *proveedorRepository) ExistsByNIT(nit string) (bool, error) {
	var count int64
	if err := r.db.Model(&modelProveedor{}).
		Where("nit = ?", nit).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *proveedorRepository) FindByCondition(cond map[string]interface{}) ([]*modelProveedor, error) {
	var lista []*modelProveedor
	if err := r.db.Where(cond).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

// FindByNombre: búsqueda case-insensitive, coincidencia en cualquier posición: %nombre%
func (r *proveedorRepository) FindByNombre(nombre string) ([]*modelProveedor, error) {
	var lista []*modelProveedor
	// Usamos ILIKE (PostgreSQL) para case-insensitive. Si usas otra DB, ajusta a LOWER(nombre) LIKE LOWER(?) .
	pattern := "%" + nombre + "%"
	if err := r.db.Where("nombre ILIKE ?", pattern).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}
