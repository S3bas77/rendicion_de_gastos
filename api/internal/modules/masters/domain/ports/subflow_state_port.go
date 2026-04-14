package ports

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

// SubflowStateRepository define la interfaz de repositorio para manejar operaciones CRUD sobre SubflowState.
type SubflowStatePort interface {
	Create(s *models.SubflowState) error
	GetByID(id uint) (*models.SubflowState, error)
	UpdateByID(s *models.SubflowState) error
	DeleteByID(id uint) error
	List(status string) ([]*models.SubflowState, error)
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.SubflowState, int64, error)
}
