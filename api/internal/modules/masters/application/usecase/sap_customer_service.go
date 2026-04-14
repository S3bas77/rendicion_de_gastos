package application

import "GoTest/internal/modules/masters/domain/models"

type SapCustomerRepository interface {
	Create(*models.SapCustomer) error
	GetByID(uint) (*models.SapCustomer, error)
	UpdateByID(*models.SapCustomer) error
	DeleteByID(uint) error
	List(status string) ([]*models.SapCustomer, error)
}

type SapCustomerService struct {
	repo SapCustomerRepository
}

func NewSapCustomerService(r SapCustomerRepository) *SapCustomerService {
	return &SapCustomerService{repo: r}
}

func (s *SapCustomerService) Create(c *models.SapCustomer) error {
	return s.repo.Create(c)
}

func (s *SapCustomerService) GetByID(id uint) (*models.SapCustomer, error) {
	return s.repo.GetByID(id)
}

func (s *SapCustomerService) UpdateByID(c *models.SapCustomer) error {
	return s.repo.UpdateByID(c)
}

func (s *SapCustomerService) DeleteByID(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *SapCustomerService) List(status string) ([]*models.SapCustomer, error) {
	return s.repo.List(status)
}
