package persistence

import (
	"context"
	"time"

	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils/filter"

	"gorm.io/gorm"
)

type GormExpenseRequestExecutionRepo struct {
	base BaseRepository[models.ExpenseRequestExecution]
	db   *gorm.DB
}

func NewExpenseRequestExecutionRepo(db *gorm.DB) ports.ExpenseRequestExecutionPort {
	return &GormExpenseRequestExecutionRepo{
		base: *NewBaseRepository[models.ExpenseRequestExecution](db),
		db:   db,
	}
}

func (r *GormExpenseRequestExecutionRepo) Create(ctx context.Context, exec *models.ExpenseRequestExecution) error {
	exec.CreatedAt = time.Now()
	exec.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Create(exec).Error
}

func (r *GormExpenseRequestExecutionRepo) Update(ctx context.Context, exec *models.ExpenseRequestExecution) error {
	exec.UpdatedAt = time.Now()
	return r.base.Update(ctx, exec)
}

func (r *GormExpenseRequestExecutionRepo) Delete(ctx context.Context, id uint) error {
	return r.base.SoftDelete(ctx, id) // si usas soft delete
}

func (r *GormExpenseRequestExecutionRepo) GetByID(ctx context.Context, id uint) (*models.ExpenseRequestExecution, error) {
	return r.base.GetByID(ctx, id)
}

func (r *GormExpenseRequestExecutionRepo) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestExecution, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.ExpenseRequestExecution{})
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)
}
