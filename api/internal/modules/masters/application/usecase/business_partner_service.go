package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
)

type BusinessPartnerService struct {
	repo ports.BusinessPartnerRepository
}

func NewBusinessPartnerService(r ports.BusinessPartnerRepository) *BusinessPartnerService {
	return &BusinessPartnerService{repo: r}
}

func (s *BusinessPartnerService) Create(bp *models.BusinessPartner) error {
	return s.repo.Create(bp)
}

/* func (s *BusinessPartnerService) UpdateByID(bp *models.BusinessPartner) error {
	return s.repo.UpdateByID(bp)
} */

func (s *BusinessPartnerService) DeleteByID(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *BusinessPartnerService) GetByID(id uint) (*models.BusinessPartner, error) {
	return s.repo.GetByID(id)
}

func (s *BusinessPartnerService) List() ([]models.BusinessPartner, error) {
	return s.repo.List()
}
