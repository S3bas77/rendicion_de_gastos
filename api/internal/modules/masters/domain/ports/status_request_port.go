package ports

import "GoTest/internal/modules/masters/domain/models"

type StatusRequestPort interface {
	// Operaciones CRUD básicas
	Create(c *models.StatusRequest) error
	GetByID(id uint) (*models.StatusRequest, error)
	UpdateByID(c *models.StatusRequest) error
	List() ([]*models.StatusRequest, error)
	DeleteByID(id uint) error
	Exists(order int) (bool, error)

	// Métodos adicionales usados por lógica de negocio
	GetByOrder(id string) (*models.StatusRequest, error)
	GetByGroupId(id int) (*models.StatusRequest, error)
}
