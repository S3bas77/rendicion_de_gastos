package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"fmt"
)

type RegionalesServices struct {
	repo ports.RegionalesPort
}

func NewRegionalesServices(repo ports.RegionalesPort) *RegionalesServices {
	return &RegionalesServices{repo: repo}
}

func (s *RegionalesServices) Create(bu *models.Regional) error {
	return s.repo.Create(bu)
}

func (s *RegionalesServices) GetByID(id int) (*models.Regional, error) {
	return s.repo.GetByID(id)
}

func (s *RegionalesServices) GetAll() ([]*models.Regional, error) {
	return s.repo.GetAll()
}

func (s *RegionalesServices) Update(bu *models.Regional) error {
	if bu.Status != "A" && bu.Status != "I" {
		return fmt.Errorf("invalid status value: %s", bu.Status)
	}
	return s.repo.Update(bu)
}

func (s *RegionalesServices) Delete(id int) error {
	return s.repo.Delete(id)
}
