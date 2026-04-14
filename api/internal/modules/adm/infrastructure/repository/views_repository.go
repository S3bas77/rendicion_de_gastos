package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	masterRepo "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/utils/filter"
	"context"
	"log"

	"gorm.io/gorm"
)

type ViewRepository struct {
	base masterRepo.BaseRepository[models.BusinessPartnersView]
	db   *gorm.DB
}

func NewViewRepository(db *gorm.DB) ports.ViewsPort {
	return &ViewRepository{db: db}
}

// getBusinessPartners implements ports.ViewsPort.
func (r *ViewRepository) GetBusinessPartners() ([]*models.BusinessPartnersView, error) {
	var result []*models.BusinessPartnersView
	err := r.db.Table("business_partners_view").Order("name").Find(&result).Error
	if err != nil {
		log.Printf("Error al consultar business_partners_view: %v", err)
		return nil, err
	}
	return result, nil
}

func (r *ViewRepository) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.BusinessPartnersView, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.BusinessPartnersView{})
	// Preloads normales
	// Aplicás el mismo flow de filtros + paginación
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)

}

func (r *ViewRepository) GetByID(id uint) (*models.BusinessPartnersView, error) {
	var bp models.BusinessPartnersView
	if err := r.db.First(&bp, id).Error; err != nil {
		return nil, err
	}
	return &bp, nil
}

func (r *ViewRepository) GetBySapCode(sapcode string) (*models.BusinessPartnersView, error) {
	var bp models.BusinessPartnersView
	if err := r.db.First(&bp, "sap_code = ?", sapcode).Error; err != nil {
		return nil, err
	}
	return &bp, nil
}
