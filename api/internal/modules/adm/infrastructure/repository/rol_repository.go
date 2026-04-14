package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"

	"gorm.io/gorm"
)

// Alias de tipo para valor unico
type modelRol = models.Rol

type rolrepository struct {
	db *gorm.DB
}

func NewRolRepository(db *gorm.DB) ports.RolPort {
	return &rolrepository{db: db}
}

// Compile-time check (opcional pero útil)
var _ ports.RolPort = (*rolrepository)(nil)

func (r *rolrepository) Create(obj *modelRol) error {
	return r.db.Create(obj).Error
}

func (r *rolrepository) Update(obj *modelRol) error {
	return r.db.Save(obj).Error
}

func (r *rolrepository) GetAll() ([]*modelRol, error) {
	var lista []*modelRol
	if err := r.db.Order("id DESC").Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *rolrepository) GetByID(id uint) (*modelRol, error) {
	var obj modelRol
	if err := r.db.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

// (Si no lo usas, puedes eliminar este método)
func (r *rolrepository) GetByUserName(username string) (*modelRol, error) {
	var obj modelRol
	if err := r.db.First(&obj, username).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *rolrepository) FindByCondition(cond map[string]interface{}) ([]*modelRol, error) {
	var lista []*modelRol
	if err := r.db.Where(cond).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *rolrepository) Delete(id uint) error {
	return r.db.Delete(&modelRol{}, id).Error
}

func (r *rolrepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelRol{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// ---------- NUEVO: existencia por nombre (case-insensitive) ----------

// Para Create: ¿existe algún rol con ese nombre?
func (r *rolrepository) ExistsByNombre(nombre string) (bool, error) {
	var count int64
	if err := r.db.Model(&modelRol{}).
		Where("LOWER(nombre) = LOWER(?)", nombre).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// Para Update: ¿existe otro rol con ese nombre, distinto del ID dado?
func (r *rolrepository) ExistsByNombreExceptID(nombre string, excludeID uint) (bool, error) {
	var count int64
	if err := r.db.Model(&modelRol{}).
		Where("LOWER(nombre) = LOWER(?) AND id <> ?", nombre, excludeID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
