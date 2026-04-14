package ports

import "GoTest/internal/modules/masters/domain/models"

type BusinessPartnerRepository interface {
	Create(bp *models.BusinessPartner) error
	DeleteByID(id uint) error
	GetByID(id uint) (*models.BusinessPartner, error)
	GetByCode(code string) (*models.BusinessPartner, error)
	List() ([]models.BusinessPartner, error)
}
