package persistence

import (
	"context"
	"time"

	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils/filter"

	"gorm.io/gorm"
)

type GormExpenseRequestModificationRepo struct {
	base BaseRepository[models.ExpenseRequestModification]
	db   *gorm.DB
}

func NewExpenseRequestModificationRepository(db *gorm.DB) ports.ExpenseRequestModificationsPort {
	return &GormExpenseRequestModificationRepo{
		base: *NewBaseRepository[models.ExpenseRequestModification](db),
		db:   db,
	}
}

func (r *GormExpenseRequestModificationRepo) Create(ctx context.Context, exec *models.ExpenseRequestModification) error {
	exec.CreatedAt = time.Now()
	exec.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Create(exec).Error
}

func (r *GormExpenseRequestModificationRepo) Update(ctx context.Context, exec *models.ExpenseRequestModification) error {
	exec.UpdatedAt = time.Now()
	return r.base.Update(ctx, exec)
}

func (r *GormExpenseRequestModificationRepo) Delete(ctx context.Context, id uint) error {
	return r.base.SoftDelete(ctx, id) // si usas soft delete
}

func (r *GormExpenseRequestModificationRepo) GetByID(ctx context.Context, id uint) (*models.ExpenseRequestModification, error) {
	return r.base.GetByID(ctx, id)
}

func (r *GormExpenseRequestModificationRepo) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestModification, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.ExpenseRequestModification{})
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)
}
