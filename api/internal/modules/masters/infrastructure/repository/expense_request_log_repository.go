package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"

	"gorm.io/gorm"
)

type ExpenseRequestLogRepo interface {
	Create(ctx context.Context, data *models.ExpenseRequestLog) error
	Update(ctx context.Context, data *models.ExpenseRequestLog) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*models.ExpenseRequestLog, error)
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestLog, int64, error)
}

type GormExpenseRequestLogRepo struct {
	base *BaseRepository[models.ExpenseRequestLog]
	db   *gorm.DB
}

func NewExpenseRequestLogRepo(db *gorm.DB) *GormExpenseRequestLogRepo {
	return &GormExpenseRequestLogRepo{
		base: NewBaseRepository[models.ExpenseRequestLog](db),
		db:   db,
	}
}

func (r *GormExpenseRequestLogRepo) Create(ctx context.Context, data *models.ExpenseRequestLog) error {
	return r.base.Create(ctx, data)
}

func (r *GormExpenseRequestLogRepo) Update(ctx context.Context, data *models.ExpenseRequestLog) error {
	return r.base.Update(ctx, data)
}

func (r *GormExpenseRequestLogRepo) Delete(ctx context.Context, id uint) error {
	return r.base.SoftDelete(ctx, id)
}

func (r *GormExpenseRequestLogRepo) GetByID(ctx context.Context, id uint) (*models.ExpenseRequestLog, error) {
	return r.base.GetByID(ctx, id)
}

func (r *GormExpenseRequestLogRepo) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestLog, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.ExpenseRequestExecution{})
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)
}
