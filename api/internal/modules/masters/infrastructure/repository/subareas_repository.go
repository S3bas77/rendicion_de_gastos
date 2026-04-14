package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type SubareaRepository struct {
	db *gorm.DB
}

// GetIdSubaraSapByIdSubareaTM implements ports.SubareasPort.
func (r *SubareaRepository) GetIdSubaraSapByIdSubareaTM(idSubareaTM string) (*models.Subarea, error) {
	var subarea models.Subarea
	if err := r.db.Where("id_subarea_tm = ?", idSubareaTM).First(&subarea).Error; err != nil {
		return nil, err
	}
	return &subarea, nil
}

// GetAllByAreaID implements ports.SubareasPort.
func (r *SubareaRepository) GetAllByAreaID(idArea int) ([]*models.Subarea, error) {
	var subareas []*models.Subarea
	if err := r.db.Where("id_area = ?", idArea).Find(&subareas).Error; err != nil {
		return nil, err
	}
	return subareas, nil
}

func NewSubareaRepo(db *gorm.DB) ports.SubareasPort {
	return &SubareaRepository{db: db}
}

func (r *SubareaRepository) Create(bu *models.Subarea) error {
	return r.db.Create(bu).Error
}

func (r *SubareaRepository) GetByID(id int) (*models.Subarea, error) {
	var bu models.Subarea
	if err := r.db.First(&bu, id).Error; err != nil {
		return nil, err
	}
	return &bu, nil
}

func (r *SubareaRepository) GetAll() ([]*models.Subarea, error) {
	var units []*models.Subarea
	if err := r.db.Find(&units).Error; err != nil {
		return nil, err
	}
	return units, nil
}

func (r *SubareaRepository) Update(bu *models.Subarea) error {
	subarea, err := r.GetByID(bu.ID)

	if err != nil {
		return err
	}
	return r.db.Model(subarea).Omit("date_created").Updates(bu).Error
}

func (r *SubareaRepository) Delete(id int) error {
	return r.db.Delete(&models.Subarea{}, id).Error
}
