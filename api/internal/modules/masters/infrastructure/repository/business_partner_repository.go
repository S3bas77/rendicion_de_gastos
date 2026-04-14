package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type businessPartnerRepo struct {
	db *gorm.DB
}

// Constructor: retorna una implementación concreta del repositorio
func NewBusinessPartnerRepositoryPG(db *gorm.DB) ports.BusinessPartnerRepository {
	return &businessPartnerRepo{db: db}
}

// Create inserta un nuevo registro en la tabla
func (r *businessPartnerRepo) Create(bp *models.BusinessPartner) error {
	return r.db.Create(bp).Error
}

// DeleteByID elimina un registro por ID
func (r *businessPartnerRepo) DeleteByID(id uint) error {
	return r.db.Delete(&models.BusinessPartner{}, id).Error
}

// GetByID obtiene un registro por ID
func (r *businessPartnerRepo) GetByID(id uint) (*models.BusinessPartner, error) {
	var bp models.BusinessPartner
	if err := r.db.First(&bp, id).Error; err != nil {
		return nil, err
	}
	return &bp, nil
}

// GetByCode retorna un registro por employee_code
func (r *businessPartnerRepo) GetByCode(code string) (*models.BusinessPartner, error) {
	var bp models.BusinessPartner
	if err := r.db.First(&bp, "bussiness_partner_sap_id = ?", code).Error; err != nil {
		return nil, err
	}
	return &bp, nil
}

// List retorna todos los registros
func (r *businessPartnerRepo) List() ([]models.BusinessPartner, error) {
	var list []models.BusinessPartner
	err := r.db.Find(&list).Error
	return list, err
}
