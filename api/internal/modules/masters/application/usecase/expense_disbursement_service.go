package application

import (
	"context"

	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"
)

type ExpenseDisbursementService struct {
	repo ports.ExpenseDisbursementPort
}

func NewExpenseDisbursementService(r ports.ExpenseDisbursementPort) *ExpenseDisbursementService {
	return &ExpenseDisbursementService{repo: r}
}

func (s *ExpenseDisbursementService) Create(ctx context.Context, d *models.ExpenseDisbursement) error {
	return s.repo.Create(ctx, d)
}

func (s *ExpenseDisbursementService) GetByID(ctx context.Context, id uint) (*models.ExpenseDisbursement, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ExpenseDisbursementService) Update(ctx context.Context, d *models.ExpenseDisbursement) error {
	return s.repo.Update(ctx, d)
}

func (s *ExpenseDisbursementService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *ExpenseDisbursementService) ListAll(
    ctx context.Context,
    filters []filter.FieldSearch,
    pagination filter.Pagination,
) ([]*models.ExpenseDisbursement, int64, *utils.Errors) {

    // saneamiento mínimo de paginación
    if pagination.Page <= 0 {
        pagination.Page = 1
    }
    if pagination.PageSize <= 0 {
        pagination.PageSize = 10
    }

    list, total, err := s.repo.ListAll(ctx, filters, pagination)
    if err != nil {
        return nil, 0, &utils.Errors{
            ErrorApp:    true,
            Status:      500,
            Message:     "No se pudieron obtener los desembolsos",
            Description: err.Error(),
        }
    }

    if list == nil {
        list = []*models.ExpenseDisbursement{}
    }
    if total < 0 {
        total = 0
    }

    return list, total, nil
}
