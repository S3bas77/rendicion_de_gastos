package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type ServiceCatalogsRepository struct {
	db *gorm.DB
}

func NewServiceCatalogsRepo(db *gorm.DB) ports.ServiceCatalogPort {
	return &ServiceCatalogsRepository{db: db}
}

func (r *ServiceCatalogsRepository) Create(bu *models.ServiceCatalog) error {
	return r.db.Create(bu).Error
}

func (r *ServiceCatalogsRepository) GetByID(id int) (*models.ServiceCatalog, error) {
	var bu models.ServiceCatalog
	if err := r.db.First(&bu, id).Error; err != nil {
		return nil, err
	}
	return &bu, nil
}

func (r *ServiceCatalogsRepository) GetAll() ([]*models.ServiceCatalog, error) {
	var units []*models.ServiceCatalog
	if err := r.db.Find(&units).Error; err != nil {
		return nil, err
	}
	return units, nil
}

func (r *ServiceCatalogsRepository) Update(bu *models.ServiceCatalog) error {
	serviceCatalog, err := r.GetByID(bu.ID)

	if err != nil {
		return err
	}
	return r.db.Model(serviceCatalog).Omit("date_created").Updates(bu).Error
}

func (r *ServiceCatalogsRepository) Delete(id int) error {
	return r.db.Delete(&models.ServiceCatalog{}, id).Error
}
