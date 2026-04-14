package repository

import (
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/modules/gastos/domain/ports"

	"gorm.io/gorm"
)

// Alias para acortar
type modelRendicionCabecera = models.RendicionCabecera

type rendicionCabeceraRepository struct {
	db *gorm.DB
}

func NewRendicionCabeceraRepository(db *gorm.DB) ports.RendicionCabeceraPort {
	return &rendicionCabeceraRepository{db: db}
}

func (r *rendicionCabeceraRepository) Create(obj *modelRendicionCabecera) error {
	return r.db.Create(obj).Error
}

func (r *rendicionCabeceraRepository) Update(obj *modelRendicionCabecera) error {
	return r.db.Save(obj).Error
}

func (r *rendicionCabeceraRepository) GetAll() ([]*modelRendicionCabecera, error) {
	var lista []*modelRendicionCabecera
	if err := r.db.Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *rendicionCabeceraRepository) GetByID(id uint) (*modelRendicionCabecera, error) {
	var obj modelRendicionCabecera
	if err := r.db.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *rendicionCabeceraRepository) Delete(id uint) error {
	return r.db.Delete(&modelRendicionCabecera{}, id).Error
}

func (r *rendicionCabeceraRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelRendicionCabecera{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// ===== Métodos extra =====

// GetByRequestNumber: buscar cabecera por request_number (exacto)
func (r *rendicionCabeceraRepository) GetByRequestNumber(reqNumber string) (*modelRendicionCabecera, error) {
	var obj modelRendicionCabecera
	if err := r.db.Where("request_number = ?", reqNumber).First(&obj).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

// FindByCondition: búsqueda genérica
func (r *rendicionCabeceraRepository) FindByCondition(cond map[string]interface{}) ([]*modelRendicionCabecera, error) {
	var lista []*modelRendicionCabecera
	if err := r.db.Where(cond).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}
