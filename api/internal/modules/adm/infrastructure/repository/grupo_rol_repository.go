package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"

	"gorm.io/gorm"
)

// Alias de tipo para valor unico
type modelGrupoRol = models.GrupoRol

type grupoRolrepository struct {
	db *gorm.DB
}

func NewGrupoRolRepository(db *gorm.DB) ports.GrupoRolPort {
	return &grupoRolrepository{db: db}
}

func (r *grupoRolrepository) Create(obj *modelGrupoRol) error {
	return r.db.Create(obj).Error
}

func (r *grupoRolrepository) Update(obj *modelGrupoRol) error {
	return r.db.Save(obj).Error
}

func (r *grupoRolrepository) GetAll() ([]*modelGrupoRol, error) {
	var lista []*modelGrupoRol
	if err := r.db.Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *grupoRolrepository) GetByID(id uint) (*modelGrupoRol, error) {
	var obj modelGrupoRol
	if err := r.db.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}
func (r *grupoRolrepository) GetByUserName(username string) (*modelGrupoRol, error) {
	var obj modelGrupoRol
	if err := r.db.First(&obj, username).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *grupoRolrepository) FindByCondition(cond map[string]interface{}) ([]*modelGrupoRol, error) {
	var lista []*modelGrupoRol
	if err := r.db.Where(cond).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *grupoRolrepository) Delete(id uint) error {
	return r.db.Delete(&modelGrupoRol{}, id).Error
}

func (r *grupoRolrepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelGrupoRol{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *grupoRolrepository) GetByGrupoID(id uint) ([]*modelGrupoRol, error) {
	var lista []*modelGrupoRol
	if err := r.db.Where("grupo_id = ?", id).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *grupoRolrepository) DeleteByGrupoID(id uint) error {
	return r.db.
		Where("grupo_id = ?", id).
		Delete(&modelGrupoRol{}).
		Error
}

func (r *grupoRolrepository) ExistsByRolID(rolID uint) (bool, error) {
	var count int64
	if err := r.db.Model(&modelGrupoRol{}).
		Where("rol_id = ?", rolID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
