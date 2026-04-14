package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"fmt"
)

type PaymentTypeService struct {
	repo ports.PaymentTypePort
}

func NewPaymentTypeService(repo ports.PaymentTypePort) *PaymentTypeService {
	return &PaymentTypeService{repo: repo}
}

func (s *PaymentTypeService) Create(bu *models.PaymentType) error {
	return s.repo.Create(bu)
}

func (s *PaymentTypeService) GetByID(id int) (*models.PaymentType, error) {
	return s.repo.GetByID(id)
}

func (s *PaymentTypeService) GetAll() ([]*models.PaymentType, error) {
	return s.repo.GetAll()
}

func (s *PaymentTypeService) Update(bu *models.PaymentType) error {
	if bu.Status != "A" && bu.Status != "I" {
		return fmt.Errorf("invalid status value: %s", bu.Status)
	}
	return s.repo.Update(bu)
}

func (s *PaymentTypeService) Delete(id int) error {
	return s.repo.Delete(id)
}
