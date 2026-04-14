package ports

import ("GoTest/internal/modules/masters/domain/models"
	"context")

type RegionalesPort interface {
	Create(bu *models.Regional) error
	GetByID(id int) (*models.Regional, error)
	GetAll() ([]*models.Regional, error)
	Update(bu *models.Regional) error
	Delete(id int) error

	GetByURegional(ctx context.Context,uRegional string) (*models.Regional, error)
}
