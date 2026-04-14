package application

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
)

type EmployeeService struct {
	port ports.EmployeePort
}

func NewEmployeeService(port ports.EmployeePort) *EmployeeService {
	return &EmployeeService{port: port}
}

func (s *EmployeeService) Create(model *models.Employee) utils.Errors {
	var fullName = model.FirstName + " " + model.LastName
	model.FullName = fullName

	err := s.port.Create(model)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: Al crear empleado", Description: err.Error()}
	}
	return utils.Errors{}
}
func (s *EmployeeService) UpdateByID(model *models.Employee) utils.Errors {
	if model.Status != "A" && model.Status != "I" {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "status invalido"}
	}
	_, err := s.port.GetByID(uint(model.ID))
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: Empleado no encontrado", Description: err.Error()}
	}
	//var fullName = model.FirstName + " " + model.LastName
	//model.FullName = fullName
	err = s.port.UpdateByID(model)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: al actualizar empleado", Description: err.Error()}
	}
	return utils.Errors{}
}
func (s *EmployeeService) DeleteByID(id uint) utils.Errors {
	err := s.port.DeleteByID(id)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: Empleado no eliminado", Description: err.Error()}
	}
	return utils.Errors{}
}
func (s *EmployeeService) GetByID(id uint) (*models.Employee, utils.Errors) {
	employee, err := s.port.GetByID(id)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Error: Empleado no encontrado", Description: err.Error()}
	}
	return employee, utils.Errors{}
}
func (s *EmployeeService) List(status string) ([]models.Employee, utils.Errors) {
	employess, err := s.port.List(status)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Error: al obtener los empleado", Description: err.Error()}
	}
	return employess, utils.Errors{}
}

func (s *EmployeeService) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) (dto.PagedResponse[models.Employee], error) {
	empleados, cantidad, err := s.port.ListAll(ctx, filters, pagination)
	if err != nil {
		return dto.PagedResponse[models.Employee]{}, fmt.Errorf("error al obtener solicitudes: %w", err)
	}

	// Convertir []*models.ExpenseRequest -> []models.ExpenseRequest
	solicitudes := make([]models.Employee, len(empleados))
	for i, ptr := range empleados {
		if ptr != nil {
			solicitudes[i] = *ptr
		}
	}

	return dto.PagedResponse[models.Employee]{
		Data:         solicitudes,
		TotalRecords: cantidad,
		Page:         pagination.Page,
		PageSize:     pagination.PageSize,
	}, nil
}
