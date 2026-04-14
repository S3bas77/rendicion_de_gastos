// internal/modules/masters/application/usecase/reference_centers_service.go
package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"fmt"
)

type ReferenceCentersService struct {
	repo ports.ReferenceCentersPort
}

func NewReferenceCentersService(repo ports.ReferenceCentersPort) *ReferenceCentersService {
	return &ReferenceCentersService{repo: repo}
}

func (s *ReferenceCentersService) Create(rc *models.ReferenceCenter) error {
	return s.repo.Create(rc)
}

func (s *ReferenceCentersService) GetByID(id int) (*models.ReferenceCenter, error) {
	return s.repo.GetByID(id)
}

func (s *ReferenceCentersService) GetAll() ([]*models.ReferenceCenter, error) {
	return s.repo.GetAll()
}

func (s *ReferenceCentersService) Update(rc *models.ReferenceCenter) error {
	if rc.Status != "A" && rc.Status != "I" {
		return fmt.Errorf("invalid status value: %s", rc.Status)
	}
	return s.repo.Update(rc)
}

func (s *ReferenceCentersService) Delete(id int) error {
	return s.repo.Delete(id)
}
