package ports

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

// RequestPort defines the interface for managing requests.
// It provides methods to create, update, delete, and retrieve requests,
// as well as to check if a request exists and to perform auto-migration.
// The interface is designed to be implemented by a repository that interacts with the database.
type RequestPort interface {
	GetByID(id uint) (*models.ExpenseRequest, error)

	Create(credito *models.ExpenseRequest) error

	UpdateByID(credito *models.ExpenseRequest) error

	UpdateRequest(asignado models.Usuario, requestCode string, processInstanceId, requestStatusId int, dataTask map[string]interface{}) (int, error)

	UpdateRequestID(expenseRequest *models.ExpenseRequest, dataTask map[string]interface{}) (int, error)

	Delete(id uint) error

	GetAll(page int, pageSize int, tipoSolicitud string) ([]models.ExpenseRequest, int64, error)

	FindByCondition(condition map[string]interface{}) ([]models.ExpenseRequest, error)

	Exists(id uint) (bool, error)

	GetByGroup(groupId int, tipoSolicitud string, page int, pageSize int) ([]models.ExpenseRequest, int64, error)

	GetByOwner(owner string, tipoSolicitud string, page int, pageSize int) ([]models.ExpenseRequest, int64, error)

	GetAsignation(statusId int, userAsigned string, tipoSolicitud string, page int, pageSize int) ([]models.ExpenseRequest, int64, error)

	GetByRequestNumber(codigoSolicitud string) (*models.ExpenseRequest, error)
	AutoMigrate() error

	// Búsqueda con filtros dinámicos + paginación + orden
	ListAll(ctx context.Context, filters []filter.FieldSearch,groupName string, pagination filter.Pagination) ([]*models.ExpenseRequest, int64, error)

	GetTotalWithFilters(filters map[string]interface{}) (float64, error)
}

type RequestingClientPort interface {
	GetByClientProjectID(id uint) (*[]models.RequestingClient, error)
	Create(requestingClient *models.RequestingClient) error
	Delete(id uint) error
}
