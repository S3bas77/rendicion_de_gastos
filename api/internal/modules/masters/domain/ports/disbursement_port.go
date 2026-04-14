package ports

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

// DisbursementRepository define la interfaz de repositorio para manejar operaciones CRUD sobre Disbursement.
type DisbursementPort interface {
	Create(d *models.Disbursement) error
	GetByID(id uint) (*models.Disbursement, error)
	UpdateByID(d *models.Disbursement) error
	DeleteByID(id uint) error
	List(status string) ([]*models.Disbursement, error)
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.Disbursement, int64, error)

	GetDisbursement(ctx context.Context, filters []filter.FieldSearch) (*models.Disbursement, error)
}
