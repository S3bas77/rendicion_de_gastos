package ports

import "GoTest/internal/modules/masters/domain/models"

type ServiceCatalogPort interface {
	Create(bu *models.ServiceCatalog) error
	GetByID(id int) (*models.ServiceCatalog, error)
	GetAll() ([]*models.ServiceCatalog, error)
	Update(bu *models.ServiceCatalog) error
	Delete(id int) error
}
