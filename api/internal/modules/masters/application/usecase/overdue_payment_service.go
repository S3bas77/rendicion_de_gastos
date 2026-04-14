package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
)

type OverduePaymentService struct {
	repo ports.OverduePaymentPort
}

func NewOverduePaymentService(repo ports.OverduePaymentPort) *OverduePaymentService {
	return &OverduePaymentService{repo: repo}
}

func (s *OverduePaymentService) Create(bu *models.OverduePayment) error {
	return s.repo.Create(bu)
}

func (s *OverduePaymentService) GetByID(id int) (*models.OverduePayment, error) {
	return s.repo.GetByID(id)
}

func (s *OverduePaymentService) GetAll() ([]*models.OverduePayment, error) {
	return s.repo.GetAll()
}

func (s *OverduePaymentService) Update(bu *models.OverduePayment) error {
	return s.repo.Update(bu)
}

func (s *OverduePaymentService) Delete(id int) error {
	return s.repo.Delete(id)
}