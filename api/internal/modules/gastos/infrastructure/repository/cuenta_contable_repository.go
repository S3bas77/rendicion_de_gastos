package repository

import (
    "GoTest/internal/modules/gastos/domain/models"
    "GoTest/internal/modules/gastos/domain/ports"

    "gorm.io/gorm"
)

// Alias de tipo para entidad
type modelCuentaContable = models.CuentaContable

type cuentaContableRepository struct {
    db *gorm.DB
}

func NewCuentaContableRepository(db *gorm.DB) ports.CuentaContablePort {
    return &cuentaContableRepository{db: db}
}

func (r *cuentaContableRepository) Create(obj *modelCuentaContable) error {
    return r.db.Create(obj).Error
}

func (r *cuentaContableRepository) Update(obj *modelCuentaContable) error {
    // Save respeta PK y actualiza campos cambiados
    return r.db.Save(obj).Error
}

func (r *cuentaContableRepository) GetAll() ([]*modelCuentaContable, error) {
    var lista []*modelCuentaContable
    if err := r.db.Find(&lista).Error; err != nil {
        return nil, err
    }
    return lista, nil
}

func (r *cuentaContableRepository) GetByID(id uint) (*modelCuentaContable, error) {
    var obj modelCuentaContable
    if err := r.db.First(&obj, id).Error; err != nil {
        return nil, err
    }
    return &obj, nil
}

// Búsqueda exacta por account_code
func (r *cuentaContableRepository) GetByCode(code string) (*modelCuentaContable, error) {
    var obj modelCuentaContable
    if err := r.db.Where("account_code = ?", code).First(&obj).Error; err != nil {
        return nil, err
    }
    return &obj, nil
}

func (r *cuentaContableRepository) FindByCondition(cond map[string]interface{}) ([]*modelCuentaContable, error) {
    var lista []*modelCuentaContable
    if err := r.db.Where(cond).Find(&lista).Error; err != nil {
        return nil, err
    }
    return lista, nil
}

func (r *cuentaContableRepository) Delete(id uint) error {
    return r.db.Delete(&modelCuentaContable{}, id).Error
}

func (r *cuentaContableRepository) Exists(id uint) (bool, error) {
    var count int64
    err := r.db.Model(&modelCuentaContable{}).Where("id = ?", id).Count(&count).Error
    return count > 0, err
}

// Verifica unicidad por account_code
func (r *cuentaContableRepository) ExistsByCode(code string) (bool, error) {
    var count int64
    if err := r.db.Model(&modelCuentaContable{}).
        Where("account_code = ?", code).
        Count(&count).Error; err != nil {
        return false, err
    }
    return count > 0, nil
}
