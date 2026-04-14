package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
	"gorm.io/gorm"
)

type SubflowStateRepository struct {
	db   *gorm.DB
	base *BaseRepository[models.SubflowState]
}

func NewSubflowStateRepository(db *gorm.DB) *SubflowStateRepository {
	return &SubflowStateRepository{
		base: NewBaseRepository[models.SubflowState](db),
		db:   db,
	}
}

func (r *SubflowStateRepository) Create(s *models.SubflowState) error {
	return r.db.Create(s).Error
}

func (r *SubflowStateRepository) GetByID(id uint) (*models.SubflowState, error) {
	var state models.SubflowState
	err := r.db.Preload("PreviousStateObj").Preload("NextStateObj").First(&state, id).Error
	return &state, err
}

func (r *SubflowStateRepository) UpdateByID(s *models.SubflowState) error {
	var existingState models.SubflowState
	if err := r.db.First(&existingState, s.ID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("subflow_state con ID %d no encontrado", s.ID)
		}
		return err
	}
	return r.db.Model(&models.SubflowState{}).Where("id = ?", s.ID).Updates(s).Error
}

func (r *SubflowStateRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.SubflowState{}, id).Error
}

func (r *SubflowStateRepository) List(status string) ([]*models.SubflowState, error) {
	var list []*models.SubflowState
	var err error
	if status == "" {
		err = r.db.Find(&list).Error
	} else {
		err = r.db.Where("status = ?", status).Find(&list).Error
	}
	return list, err
}

func (r *SubflowStateRepository) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.SubflowState, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.SubflowState{})
	query.Preload("PreviousStateObj").Preload("NextStateObj")
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)
}
