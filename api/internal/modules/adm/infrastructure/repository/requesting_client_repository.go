package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"

	"gorm.io/gorm"
)

type requestingClientRepository struct {
	db *gorm.DB
}

func NewRequestingClientRepository(db *gorm.DB) ports.RequestingClientPort {

	return &requestingClientRepository{db: db}
}

func (s *requestingClientRepository) Create(client *models.RequestingClient) error {
	return s.db.Create(client).Error
}

func (s *requestingClientRepository) Delete(id uint) error {
	panic("unimplemented")
}

func (s *requestingClientRepository) GetByClientProjectID(id uint) (*[]models.RequestingClient, error) {
	var obj []models.RequestingClient
	if err := s.db.Where("client_project_id = ?", id).Order("id DESC").Find(&obj).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}
