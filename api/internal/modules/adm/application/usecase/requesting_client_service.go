package usecase

// Compare this snippet from internal/modules/adm/domain/models/user.go:
// package models
import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/utils"
)

type RequestingClientService struct {
	port ports.RequestingClientPort
}

func NewRequestingClientService(port ports.RequestingClientPort) *RequestingClientService {
	return &RequestingClientService{port: port}
}

func (s *RequestingClientService) Create(model *models.RequestingClient) utils.Errors {

	if model == nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "model cannot be nil"}
	}

	err := s.port.Create(model)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error al crear el cliente solicitante", Description: err.Error()}
	}

	return utils.Errors{}
}

func (s *RequestingClientService) GetByClientProjectID(id uint) (*[]models.RequestingClient, utils.Errors) {
	result, err := s.port.GetByClientProjectID(id)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Error al obtener clientes", Description: err.Error()}
	}
	return result, utils.Errors{}
}

func (s *RequestingClientService) Delete(id uint) utils.Errors {
	err := s.port.Delete(id)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error al eliminar cliente", Description: err.Error()}
	}
	return utils.Errors{}
}
