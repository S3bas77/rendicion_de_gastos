package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
)

type ServiceCatalogsService struct {
	repo ports.ServiceCatalogPort
}

func NewServiceCatalogsService(repo ports.ServiceCatalogPort) *ServiceCatalogsService {
	return &ServiceCatalogsService{repo: repo}
}

func (s *ServiceCatalogsService) Create(bu *models.ServiceCatalog) error {
	return s.repo.Create(bu)
}

func (s *ServiceCatalogsService) GetByID(id int) (*models.ServiceCatalog, error) {
	return s.repo.GetByID(id)
}

func (s *ServiceCatalogsService) GetAll() ([]*models.ServiceCatalog, error) {
	return s.repo.GetAll()
}

func (s *ServiceCatalogsService) Update(bu *models.ServiceCatalog) error {
	return s.repo.Update(bu)
}

func (s *ServiceCatalogsService) Delete(id int) error {
	return s.repo.Delete(id)
}