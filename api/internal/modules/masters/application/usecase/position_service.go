package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"fmt"
	//"time"
)

type PositionService struct {
	repo ports.PositionPort
}

func NewPositionService(repo ports.PositionPort) *PositionService {
	return &PositionService{repo: repo}
}

func (s *PositionService) Create(bu *models.Position) error {
	return s.repo.Create(bu)
}

func (s *PositionService) GetByID(id uint) (*models.Position, error) {
	return s.repo.GetByID(id)
}

func (s *PositionService) GetAll() ([]*models.Position, error) {
	return s.repo.GetAll()
}

func (s *PositionService) Update(bu *models.Position) error {
	if bu.Status != "A" && bu.Status != "I" {
		return fmt.Errorf("invalid status value: %s", bu.Status)
	}
	return s.repo.Update(bu)
}

func (s *PositionService) Delete(id uint) error {
	return s.repo.Delete(id)
}
