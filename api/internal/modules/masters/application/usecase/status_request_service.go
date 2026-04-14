package application

import (
	"GoTest/internal/modules/masters/domain/models"
)

type StatusRequestService struct {
	repo StatusRequestRepository
}

type StatusRequestRepository interface {
	Create(*models.StatusRequest) error
	GetByID(uint) (*models.StatusRequest, error)
	UpdateByID(*models.StatusRequest) error
	DeleteByID(uint) error
	List() ([]*models.StatusRequest, error)
	GetByOrder(order string) (*models.StatusRequest, error) // ← agregado
}

func NewStatusRequestService(r StatusRequestRepository) *StatusRequestService {
	return &StatusRequestService{repo: r}
}

func (s *StatusRequestService) Create(sr *models.StatusRequest) error {
	return s.repo.Create(sr)
}

func (s *StatusRequestService) GetByID(id uint) (*models.StatusRequest, error) {
	return s.repo.GetByID(id)
}

func (s *StatusRequestService) UpdateByID(sr *models.StatusRequest) error {
	return s.repo.UpdateByID(sr)
}

func (s *StatusRequestService) DeleteByID(id uint) error {
	return s.repo.DeleteByID(id)
}

func (s *StatusRequestService) List() ([]*models.StatusRequest, error) {
	return s.repo.List()
}

func (s *StatusRequestService) GetByOrder(order string) (*models.StatusRequest, error) {
	return s.repo.GetByOrder(order)
}
