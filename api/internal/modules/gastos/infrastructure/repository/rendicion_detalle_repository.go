package repository

import (
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/modules/gastos/domain/ports"

	"gorm.io/gorm"
)

// Alias para acortar
type modelRendicionDetalle = models.RendicionDetalle

type rendicionDetalleRepository struct {
	db *gorm.DB
}

func NewRendicionDetalleRepository(db *gorm.DB) ports.RendicionDetallePort {
	return &rendicionDetalleRepository{db: db}
}

// helper para aplicar todos los Preload necesarios (Proveedor + GastoCategoria)
func (r *rendicionDetalleRepository) withPreloads(tx *gorm.DB) *gorm.DB {
	return tx.
		Preload("Proveedor", func(tx *gorm.DB) *gorm.DB {
			return tx.Select("id", "supplier_name", "supplier_sap_code", "supplier_nit", "status")
		}).
		Preload("GastoSubcategoria", func(tx *gorm.DB) *gorm.DB {
			return tx.Select("id", "name", "status", "cuenta_contable_nro", "gasto_categoria_id", "cuenta_contable_id")
		}).
		// opcionales: nested preloads si los necesitas en la respuesta
		Preload("GastoSubcategoria.GastoCategoria", func(tx *gorm.DB) *gorm.DB {
			return tx.Select("id", "name", "status")
		}).
		Preload("GastoSubcategoria.CuentaContable", func(tx *gorm.DB) *gorm.DB {
			return tx.Select("id", "account_code", "account_name", "status")
		})
}

func (r *rendicionDetalleRepository) Create(obj *modelRendicionDetalle) error {
	return r.db.Create(obj).Error
}

func (r *rendicionDetalleRepository) Update(obj *modelRendicionDetalle) error {
	return r.db.Save(obj).Error
}

func (r *rendicionDetalleRepository) GetAll() ([]*modelRendicionDetalle, error) {
	var lista []*modelRendicionDetalle
	if err := r.withPreloads(r.db).
		Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *rendicionDetalleRepository) GetByID(id uint) (*modelRendicionDetalle, error) {
	var obj modelRendicionDetalle
	if err := r.withPreloads(r.db).
		First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *rendicionDetalleRepository) Delete(id uint) error {
	return r.db.Delete(&modelRendicionDetalle{}, id).Error
}

func (r *rendicionDetalleRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelRendicionDetalle{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// ===== Métodos extra =====

// GetByRendicionCabeceraID: listar detalles por cabecera (FK)
func (r *rendicionDetalleRepository) GetByRendicionCabeceraID(cabID uint) ([]*modelRendicionDetalle, error) {
	var lista []*modelRendicionDetalle
	if err := r.withPreloads(r.db).
		Where("rendicion_cabecera_id = ?", cabID).
		Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

// FindByCondition: búsqueda genérica
func (r *rendicionDetalleRepository) FindByCondition(cond map[string]interface{}) ([]*modelRendicionDetalle, error) {
	var lista []*modelRendicionDetalle
	if err := r.withPreloads(r.db).
		Where(cond).
		Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

// Listar por user_created (case-insensitive). Excluye NULLs.
func (r *rendicionDetalleRepository) ListByUserCreated(user string) ([]*modelRendicionDetalle, error) {
	var lista []*modelRendicionDetalle
	if err := r.withPreloads(r.db).
		Where("user_created IS NOT NULL AND LOWER(user_created) = LOWER(?)", user).
		Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

// Listar por parent_tipo (ej: "informe-rendicion" o "conciliacion")
func (r *rendicionDetalleRepository) ListByParentTipo(parentTipo string) ([]*modelRendicionDetalle, error) {
	var lista []*modelRendicionDetalle
	if err := r.withPreloads(r.db).
		Where("parent_tipo = ?", parentTipo).
		Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

// Listar por user_created + parent_tipo (útil cuando quieras ambos filtros)
func (r *rendicionDetalleRepository) ListByUserAndParent(user, parentTipo string) ([]*modelRendicionDetalle, error) {
	var lista []*modelRendicionDetalle
	if err := r.withPreloads(r.db).
		Where("user_created IS NOT NULL AND LOWER(user_created) = LOWER(?)", user).
		Where("parent_tipo = ?", parentTipo).
		Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}
