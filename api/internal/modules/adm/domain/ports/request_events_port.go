package ports

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

type RequestEventsPort interface {
	GetByID(id uint) (*models.ExpenseRequestEvents, error)
	Create(detalle *models.ExpenseRequestEvents) error
	Update(detalle *models.ExpenseRequestEvents) error
	UpdateByTaskId(taskId int, requestNumber, action string) (*models.ExpenseRequestEvents, error)
	GetAll(page int, pageSize int, tipoSolicitud string) ([]models.ExpenseRequestEvents, int64, error)
	FindByCondition(condition map[string]interface{}) ([]models.ExpenseRequestEvents, error)
	Exists(id uint) (bool, error)
	AutoMigrate() error

	// Agrega este método:
	GetByTask(taskId int, requestNumber string) (*models.ExpenseRequestEvents, error)
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestEvents, int64, error)
	GetEvento(ctx context.Context, filters []filter.FieldSearch) (*models.ExpenseRequestEvents, error)
	GetPendingByRequestNumber(requestNumber string) (*models.ExpenseRequestEvents, error)
}
