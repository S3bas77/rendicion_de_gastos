package usecase

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
)

type RequestEventService struct {
	repository ports.RequestEventsPort // Interfaz de acceso al repositorio
}

func NewRequestEventsService(repository ports.RequestEventsPort) *RequestEventService {
	return &RequestEventService{repository: repository}
}

// GetByID obtiene un ExpenseRequestEvent por su ID
func (s *RequestEventService) GetByID(id uint) (*models.ExpenseRequestEvents, error) {
	return s.repository.GetByID(id)
}

// Create crea un nuevo ExpenseRequestEvent
func (s *RequestEventService) Create(detalle *models.ExpenseRequestEvents) error {
	return s.repository.Create(detalle)
}

// AutoMigrate realiza la migración automática de la base de datos
func (s *RequestEventService) AutoMigrate() error {
	return s.repository.AutoMigrate()
}

// GetByTask obtiene un ExpenseRequestEvent por taskId y requestNumber
func (s *RequestEventService) GetByTask(taskId int, requestNumber string) (*models.ExpenseRequestEvents, error) {
	return s.repository.GetByTask(taskId, requestNumber)
}

// ListAll obtiene todos los ExpenseRequestEvents con filtros y paginación
func (s *RequestEventService) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) (dto.PagedResponse[models.ExpenseRequestEvents], error) {
	solicitudesPtr, cantidad, err := s.repository.ListAll(ctx, filters, pagination)
	if err != nil {
		return dto.PagedResponse[models.ExpenseRequestEvents]{}, fmt.Errorf("error al obtener eventod: %w", err)
	}

	// Convertir []*models.ExpenseRequest -> []models.ExpenseRequest
	solicitudes := make([]models.ExpenseRequestEvents, len(solicitudesPtr))
	for i, ptr := range solicitudesPtr {
		if ptr != nil {
			solicitudes[i] = *ptr
		}
	}

	return dto.PagedResponse[models.ExpenseRequestEvents]{
		Data:         solicitudes,
		TotalRecords: cantidad,
		Page:         pagination.Page,
		PageSize:     pagination.PageSize,
	}, nil
}
func (s *RequestEventService) GetPendingByRequestNumber(requestNumber string) (*models.ExpenseRequestEvents, error) {
    return s.repository.GetPendingByRequestNumber(requestNumber)
}

func (s *RequestEventService) Update(detalle *models.ExpenseRequestEvents) error {
	return s.repository.Update(detalle)
}
