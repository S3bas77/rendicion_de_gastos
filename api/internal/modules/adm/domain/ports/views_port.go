package ports

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

type ViewsPort interface {
	GetBusinessPartners() ([]*models.BusinessPartnersView, error)

	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.BusinessPartnersView, int64, error)
	GetByID(id uint) (*models.BusinessPartnersView, error)

	GetBySapCode(id string) (*models.BusinessPartnersView, error)
}
