// internal/modules/adm/infrastructure/repository/grupo_repository.go
package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"

	"gorm.io/gorm"
)

// Alias de tipo
type modelGrupo = models.Grupo

type grupoRepository struct {
	db *gorm.DB
}

func NewGrupoRepository(db *gorm.DB) ports.GrupoPort {
	return &grupoRepository{db: db}
}

// Compile-time check: confirma que implementa la interfaz
var _ ports.GrupoPort = (*grupoRepository)(nil)

func (r *grupoRepository) Create(obj *modelGrupo) error {
	return r.db.Create(obj).Error
}

func (r *grupoRepository) Update(obj *modelGrupo) error {
	return r.db.Save(obj).Error
}

func (r *grupoRepository) GetAll() ([]*modelGrupo, error) {
	var lista []*modelGrupo
	if err := r.db.Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *grupoRepository) GetByID(id uint) (*modelGrupo, error) {
	var obj modelGrupo
	if err := r.db.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

// (Opcional) helper si lo usas en algún lado
func (r *grupoRepository) GetByName(name string) (*models.Grupo, error) {
	var obj modelGrupo
	if err := r.db.Where("LOWER(nombre) = LOWER(?)", name).First(&obj).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *grupoRepository) FindByCondition(cond map[string]interface{}) ([]*modelGrupo, error) {
	var lista []*modelGrupo
	if err := r.db.Where(cond).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *grupoRepository) Delete(id uint) error {
	return r.db.Delete(&modelGrupo{}, id).Error
}

func (r *grupoRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelGrupo{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// ---- Unicidad por nombre (case-insensitive)

func (r *grupoRepository) ExistsByNombre(nombre string) (bool, error) {
	var count int64
	if err := r.db.Model(&modelGrupo{}).
		Where("LOWER(nombre) = LOWER(?)", nombre).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// Para Update: valida duplicado excluyendo el propio ID
func (r *grupoRepository) ExistsByNombreExceptID(nombre string, excludeID uint) (bool, error) {
	var count int64
	if err := r.db.Model(&modelGrupo{}).
		Where("LOWER(nombre) = LOWER(?) AND id <> ?", nombre, excludeID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
