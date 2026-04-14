package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"GoTest/internal/utils/filter"
	"context"
	"time"

	"gorm.io/gorm"
)

type GormExpenseDisbursementRepo struct {
	base BaseRepository[models.ExpenseDisbursement]
	db   *gorm.DB
}

func NewExpenseDisbursementRepo(db *gorm.DB) ports.ExpenseDisbursementPort {
	return &GormExpenseDisbursementRepo{
		base: *NewBaseRepository[models.ExpenseDisbursement](db),
		db:   db,
	}
}

func (r *GormExpenseDisbursementRepo) Create(ctx context.Context, disbursement *models.ExpenseDisbursement) error {
	disbursement.CreatedAt = time.Now()
	disbursement.Status = "A"
	return r.db.WithContext(ctx).Create(disbursement).Error
}

func (r *GormExpenseDisbursementRepo) GetByID(ctx context.Context, id uint) (*models.ExpenseDisbursement, error) {
	return r.base.GetByID(ctx, id)
}

func (r *GormExpenseDisbursementRepo) Update(ctx context.Context, disbursement *models.ExpenseDisbursement) error {
	disbursement.UpdatedAt = time.Now()
	return r.base.Update(ctx, disbursement)
}

func (r *GormExpenseDisbursementRepo) Delete(ctx context.Context, id uint) error {
	return r.base.SoftDelete(ctx, id)
}

func (r *GormExpenseDisbursementRepo) ListAll(
	ctx context.Context,
	filters []filter.FieldSearch,
	pagination filter.Pagination,
) ([]*models.ExpenseDisbursement, int64, error) {

	query := r.db.WithContext(ctx).Model(&models.ExpenseDisbursement{})
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)
}
