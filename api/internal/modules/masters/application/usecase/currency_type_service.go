package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"fmt"
	//"time"
)

type CurrencyTypeService struct {
	repo ports.CurrentTypePort
}

func NewCurrencyTypeService(repo ports.CurrentTypePort) *CurrencyTypeService {
	return &CurrencyTypeService{repo: repo}
}

func (s *CurrencyTypeService) Create(bu *models.CurrencyType) error {
	return s.repo.Create(bu)
}

func (s *CurrencyTypeService) GetByID(id int) (*models.CurrencyType, error) {
	return s.repo.GetByID(id)
}

func (s *CurrencyTypeService) GetAll() ([]*models.CurrencyType, error) {
	return s.repo.GetAll()
}

func (s *CurrencyTypeService) Update(bu *models.CurrencyType) error {
	if bu.Status != "A" && bu.Status != "I" {
		return fmt.Errorf("invalid status value: %s", bu.Status)
	}
	return s.repo.Update(bu)
}

func (s *CurrencyTypeService) Delete(id int) error {
	return s.repo.Delete(id)
}
