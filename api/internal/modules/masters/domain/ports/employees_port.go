package ports

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

type EmployeePort interface {
	Create(bp *models.Employee) error
	UpdateByID(bp *models.Employee) error
	DeleteByID(id uint) error
	GetByID(id uint) (*models.Employee, error)
	GetByCode(code string) (*models.Employee, error)
	List(status string) ([]models.Employee, error)
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.Employee, int64, error)
	GetEmpleado(ctx context.Context, filters []filter.FieldSearch) (*models.Employee, error)
}
