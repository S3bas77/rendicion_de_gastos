package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"

	"log"
	"time"

	"gorm.io/gorm"
)

type RequestEventsRepository struct {
	base persistence.BaseRepository[models.ExpenseRequestEvents]
	db   *gorm.DB
}

func NewRequestEventsRepository(db *gorm.DB) ports.RequestEventsPort {

	return &RequestEventsRepository{db: db}
}

func (s *RequestEventsRepository) AutoMigrate() error {
	return s.db.AutoMigrate(&models.ExpenseRequestEvents{})
}

func (s *RequestEventsRepository) Create(expenseRequestEvents *models.ExpenseRequestEvents) error {
	log.Println("INFO: "+s.db.Name(), "Creating expense request event:", *expenseRequestEvents)
	return s.db.Create(expenseRequestEvents).Error
}

func (s *RequestEventsRepository) Delete(id uint) error {
	panic("unimplemented")
}

func (s *RequestEventsRepository) Exists(id uint) (bool, error) {
	panic("unimplemented")
}

func (s *RequestEventsRepository) FindByCondition(condition map[string]interface{}) ([]models.ExpenseRequestEvents, error) {
	panic("unimplemented")
}

func (s *RequestEventsRepository) GetAll(page int, pageSize int, tipoSolicitud string) ([]models.ExpenseRequestEvents, int64, error) {
	panic("unimplemented")
}

func (s *RequestEventsRepository) GetByID(id uint) (*models.ExpenseRequestEvents, error) {
	var obj models.ExpenseRequestEvents
	if err := s.db.
		First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

// GetByTask implements ports.RequestEventsPort.

func (s *RequestEventsRepository) GetByTask(taskId int, requestNumber string) (*models.ExpenseRequestEvents, error) {
	log.Println("INFO: "+s.db.Name(), "Get by task expense request event:", taskId, requestNumber)
	var obj models.ExpenseRequestEvents
	err := s.db.Where("task_id = ?", taskId).Where("request_number=?", requestNumber).First(&obj).Error
	if err != nil {
		log.Printf("Error al obtener el evento: %v", err.Error())
		return nil, err
	}
	return &obj, nil
}
func (s *RequestEventsRepository) Update(events *models.ExpenseRequestEvents) error {
	eventTask, err := s.GetByID(events.ID)
	if err != nil {
		log.Printf("Error al obtener el evento: %v", err.Error())
		return err
	}

	return s.db.Model(eventTask).Updates(events).Error

}

// GetPendingByRequestNumber obtiene el último evento pendiente (sin action_event) para una solicitud
func (s *RequestEventsRepository) GetPendingByRequestNumber(requestNumber string) (*models.ExpenseRequestEvents, error) {
	log.Println("INFO:", s.db.Name(), "Get pending task by request number:", requestNumber)

	var event models.ExpenseRequestEvents

	err := s.db.
		Where("request_number = ?", requestNumber).
		Where("(action_event IS NULL OR action_event = '')").
		Order("id DESC"). // traer el último evento creado
		First(&event).Error

	if err != nil {
		log.Printf("No pending event found for request_number=%s | err=%v", requestNumber, err)
		return nil, err
	}

	return &event, nil
}


// UpdateByTaskId implements ports.RequestEventsPort.
func (s *RequestEventsRepository) UpdateByTaskId(taskId int, requestNumber, action string) (*models.ExpenseRequestEvents, error) {
	log.Println("INFO: "+s.db.Name(), "Update task by id expense request event:", taskId, requestNumber)
	eventTask, err := s.GetByTask(taskId, requestNumber)
	if err != nil {
		log.Printf("Error al obtener el evento: %v", err.Error())
		return nil, err
	}
	now := time.Now()
	var updates = map[string]interface{}{}
	if eventTask.TaskId == 0 {
		updates = map[string]interface{}{
			"action_event": action,
			"start_date":   now,
			"end_date":     now,
		}
	}
	updates = map[string]interface{}{
		"action_event": action,
		"end_date":     now,
	}

	//return s.db.Model(eventTask).Updates(updates).Error
	// Realizar la actualización en la base de datos
	err = s.db.Model(eventTask).Updates(updates).Error
	if err != nil {
		log.Printf("Error al actualizar el evento: %v", err)
		return nil, err
	}

	// Obtener el evento actualizado
	var updatedEvent models.ExpenseRequestEvents
	err = s.db.First(&updatedEvent, eventTask.ID).Error
	if err != nil {
		log.Printf("Error al obtener el evento actualizado: %v", err)
		return nil, err
	}

	// Devolver el evento actualizado
	return &updatedEvent, nil
}

func (r *RequestEventsRepository) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestEvents, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.ExpenseRequestEvents{})
	// Preloads normales
	query = query.
		Preload("UsuarioAsignado").
		Preload("Group")
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)
}

func (r *RequestEventsRepository) GetEvento(ctx context.Context, filters []filter.FieldSearch) (*models.ExpenseRequestEvents, error) {
	query := r.db.WithContext(ctx).Model(&models.ExpenseRequestEvents{})
	// Preloads normales
	query = query.
		Preload("UsuarioAsignado").
		Preload("Group")
	lista, total, err := r.base.ListAllWithQuery(ctx, query, filters, filter.Pagination{
		Page:     1,
		PageSize: 1,
		SortBy:   "id",
		SortDesc: true,
	})
	if err != nil {
		return nil, err
	}
	if total == 0 {
		return nil, fmt.Errorf("Event not found")
	}

	return lista[0], nil
}
