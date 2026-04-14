package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"

	"gorm.io/gorm"
)

// Alias de tipo para valor unico
type modelRolPermiso = models.RolPermiso

type rolPermisoRepository struct {
	db *gorm.DB
}

func NewRolPermisoRepository(db *gorm.DB) ports.RolPermisoPort {
	return &rolPermisoRepository{db: db}
}

func (r *rolPermisoRepository) Create(obj *modelRolPermiso) error {
	return r.db.Create(obj).Error
}

func (r *rolPermisoRepository) Update(obj *modelRolPermiso) error {
	return r.db.Save(obj).Error
}

func (r *rolPermisoRepository) GetAll() ([]*modelRolPermiso, error) {
	var lista []*modelRolPermiso
	if err := r.db.Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *rolPermisoRepository) GetByID(id uint) (*modelRolPermiso, error) {
	var obj modelRolPermiso
	if err := r.db.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}
func (r *rolPermisoRepository) GetByUserName(username string) (*modelRolPermiso, error) {
	var obj modelRolPermiso
	if err := r.db.First(&obj, username).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *rolPermisoRepository) FindByCondition(cond map[string]interface{}) ([]*modelRolPermiso, error) {
	var lista []*modelRolPermiso
	if err := r.db.Where(cond).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *rolPermisoRepository) Delete(id uint) error {
	return r.db.Delete(&modelRolPermiso{}, id).Error
}

func (r *rolPermisoRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelRolPermiso{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *rolPermisoRepository) GetByRolID(id uint) ([]*modelRolPermiso, error) {
	var lista []*modelRolPermiso
	if err := r.db.Where("rol_id = ?", id).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *rolPermisoRepository) DeleteByRolID(id uint) error {
	return r.db.
		Where("rol_id = ?", id).
		Delete(&modelRolPermiso{}).
		Error
}
