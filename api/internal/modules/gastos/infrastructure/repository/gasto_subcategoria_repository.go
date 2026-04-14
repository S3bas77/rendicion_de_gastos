package repository

import (
    "GoTest/internal/modules/gastos/domain/models"
    "GoTest/internal/modules/gastos/domain/ports"

    "gorm.io/gorm"
)

// ====== GastoSubcategoria Repository ======

type modelGastoSubcategoria = models.GastoSubcategoria

type gastoSubcategoriaRepository struct {
    db *gorm.DB
}

func NewGastoSubcategoriaRepository(db *gorm.DB) ports.GastoSubcategoriaPort {
    return &gastoSubcategoriaRepository{db: db}
}

// Helper para aplicar siempre los Preload necesarios
func (r *gastoSubcategoriaRepository) withJoins(tx *gorm.DB) *gorm.DB {
    return tx.
        Preload("GastoCategoria").
        Preload("CuentaContable")
}

func (r *gastoSubcategoriaRepository) Create(obj *modelGastoSubcategoria) error {
    return r.db.Create(obj).Error
}

func (r *gastoSubcategoriaRepository) Update(obj *modelGastoSubcategoria) error {
    return r.db.Save(obj).Error
}

func (r *gastoSubcategoriaRepository) GetAll() ([]*modelGastoSubcategoria, error) {
    var lista []*modelGastoSubcategoria
    if err := r.withJoins(r.db).Find(&lista).Error; err != nil {
        return nil, err
    }
    return lista, nil
}

func (r *gastoSubcategoriaRepository) GetByID(id uint) (*modelGastoSubcategoria, error) {
    var obj modelGastoSubcategoria
    if err := r.withJoins(r.db).First(&obj, id).Error; err != nil {
        return nil, err
    }
    return &obj, nil
}

func (r *gastoSubcategoriaRepository) Delete(id uint) error {
    return r.db.Delete(&modelGastoSubcategoria{}, id).Error
}

func (r *gastoSubcategoriaRepository) Exists(id uint) (bool, error) {
    var count int64
    if err := r.db.Model(&modelGastoSubcategoria{}).Where("id = ?", id).Count(&count).Error; err != nil {
        return false, err
    }
    return count > 0, nil
}

// ---- Adicionales ----

func (r *gastoSubcategoriaRepository) FindByCategoriaID(categoriaID uint) ([]*modelGastoSubcategoria, error) {
    var lista []*modelGastoSubcategoria
    if err := r.withJoins(r.db).
        Where("gasto_categoria_id = ?", categoriaID).
        Find(&lista).Error; err != nil {
        return nil, err
    }
    return lista, nil
}

func (r *gastoSubcategoriaRepository) FindByCuentaContableID(cuentaID uint) ([]*modelGastoSubcategoria, error) {
    var lista []*modelGastoSubcategoria
    if err := r.withJoins(r.db).
        Where("cuenta_contable_id = ?", cuentaID).
        Find(&lista).Error; err != nil {
        return nil, err
    }
    return lista, nil
}

func (r *gastoSubcategoriaRepository) GetByNameInCategoria(categoriaID uint, name string) (*modelGastoSubcategoria, error) {
    var obj modelGastoSubcategoria
    // name es NULLABLE; aquí asumimos match exacto cuando viene valor
    if err := r.withJoins(r.db).
        Where("gasto_categoria_id = ? AND name = ?", categoriaID, name).
        First(&obj).Error; err != nil {
        return nil, err
    }
    return &obj, nil
}

func (r *gastoSubcategoriaRepository) ExistsByNameInCategoria(categoriaID uint, name string) (bool, error) {
    var count int64
    if err := r.db.Model(&modelGastoSubcategoria{}).
        Where("gasto_categoria_id = ? AND name = ?", categoriaID, name).
        Count(&count).Error; err != nil {
        return false, err
    }
    return count > 0, nil
}

func (r *gastoSubcategoriaRepository) GetActiveByCategoriaID(categoriaID uint) ([]*modelGastoSubcategoria, error) {
    var lista []*modelGastoSubcategoria
    if err := r.withJoins(r.db).
        Where("gasto_categoria_id = ? AND status = 'A'", categoriaID).
        Find(&lista).Error; err != nil {
        return nil, err
    }
    return lista, nil
}

func (r *gastoSubcategoriaRepository) GetByIDWithJoins(id uint) (*modelGastoSubcategoria, error) {
    var obj modelGastoSubcategoria
    if err := r.withJoins(r.db).
        First(&obj, id).Error; err != nil {
        return nil, err
    }
    return &obj, nil
}

func (r *gastoSubcategoriaRepository) FindByCondition(cond map[string]interface{}) ([]*modelGastoSubcategoria, error) {
    var lista []*modelGastoSubcategoria
    if err := r.withJoins(r.db).
        Where(cond).
        Find(&lista).Error; err != nil {
        return nil, err
    }
    return lista, nil
}
