package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type StatusRequestRepository struct {
	db *gorm.DB
}

func NewStatusRequestRepository(db *gorm.DB) ports.StatusRequestPort {
	return &StatusRequestRepository{db: db}
}

func (r *StatusRequestRepository) Create(s *models.StatusRequest) error {
	return r.db.Create(s).Error
}

func (r *StatusRequestRepository) GetByID(id uint) (*models.StatusRequest, error) {
	var sr models.StatusRequest
	if err := r.db.First(&sr, id).Error; err != nil {
		return nil, err
	}
	return &sr, nil
}

func (r *StatusRequestRepository) UpdateByID(s *models.StatusRequest) error {
	return r.db.Model(&models.StatusRequest{}).Where("id = ?", s.ID).Updates(map[string]interface{}{
		"orden":        s.Orden,
		"descripcion":  s.Descripcion,
		"status":       s.Status,
		"user_updated": s.UserUpdated,
		"date_updated": s.DateUpdated,
	}).Error
}

func (r *StatusRequestRepository) List() ([]*models.StatusRequest, error) {
	var list []*models.StatusRequest
	err := r.db.Find(&list).Error
	return list, err
}

func (r *StatusRequestRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.StatusRequest{}, id).Error
}

func (r *StatusRequestRepository) Exists(order int) (bool, error) {
	var count int64
	err := r.db.Model(&models.StatusRequest{}).Where("orden = ?", order).Count(&count).Error
	return count > 0, err
}

func (r *StatusRequestRepository) GetByOrder(order string) (*models.StatusRequest, error) {
	var sr models.StatusRequest
	if err := r.db.Where("orden = ?", order).First(&sr).Error; err != nil {
		return nil, err
	}
	return &sr, nil
}

func (r *StatusRequestRepository) GetByGroupId(id int) (*models.StatusRequest, error) {
	var obj models.StatusRequest
	err := r.db.Where("group_id = ?", id).First(&obj).Error
	if err != nil {
		return nil, err
	}
	return &obj, nil
}
