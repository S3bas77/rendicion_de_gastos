package repository

import (
    "GoTest/internal/modules/gastos/domain/models"
    "GoTest/internal/modules/gastos/domain/ports"

    "gorm.io/gorm"
)

// ====== GastoCategoria Repository ======

type modelGastoCategoria = models.GastoCategoria

type gastoCategoriaRepository struct {
    db *gorm.DB
}

func NewGastoCategoriaRepository(db *gorm.DB) ports.GastoCategoriaPort {
    return &gastoCategoriaRepository{db: db}
}

func (r *gastoCategoriaRepository) Create(obj *modelGastoCategoria) error {
    return r.db.Create(obj).Error
}

func (r *gastoCategoriaRepository) Update(obj *modelGastoCategoria) error {
    return r.db.Save(obj).Error
}

func (r *gastoCategoriaRepository) GetAll() ([]*modelGastoCategoria, error) {
    var lista []*modelGastoCategoria
    if err := r.db.Find(&lista).Error; err != nil {
        return nil, err
    }
    return lista, nil
}

func (r *gastoCategoriaRepository) GetByID(id uint) (*modelGastoCategoria, error) {
    var obj modelGastoCategoria
    if err := r.db.First(&obj, id).Error; err != nil {
        return nil, err
    }
    return &obj, nil
}

func (r *gastoCategoriaRepository) Delete(id uint) error {
    return r.db.Delete(&modelGastoCategoria{}, id).Error
}

func (r *gastoCategoriaRepository) Exists(id uint) (bool, error) {
    var count int64
    if err := r.db.Model(&modelGastoCategoria{}).Where("id = ?", id).Count(&count).Error; err != nil {
        return false, err
    }
    return count > 0, nil
}

// ---- Adicionales ----

func (r *gastoCategoriaRepository) GetByName(name string) (*modelGastoCategoria, error) {
    var obj modelGastoCategoria
    if err := r.db.Where("name = ?", name).First(&obj).Error; err != nil {
        return nil, err
    }
    return &obj, nil
}

func (r *gastoCategoriaRepository) ExistsByName(name string) (bool, error) {
    var count int64
    if err := r.db.Model(&modelGastoCategoria{}).Where("name = ?", name).Count(&count).Error; err != nil {
        return false, err
    }
    return count > 0, nil
}

func (r *gastoCategoriaRepository) GetActive() ([]*modelGastoCategoria, error) {
    var lista []*modelGastoCategoria
    if err := r.db.Where("status = 'A'").Find(&lista).Error; err != nil {
        return nil, err
    }
    return lista, nil
}

func (r *gastoCategoriaRepository) FindByCondition(cond map[string]interface{}) ([]*modelGastoCategoria, error) {
    var lista []*modelGastoCategoria
    if err := r.db.Where(cond).Find(&lista).Error; err != nil {
        return nil, err
    }
    return lista, nil
}
