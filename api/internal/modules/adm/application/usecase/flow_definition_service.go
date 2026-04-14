package usecase

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
)

type FlowDefinitionService struct {
	port ports.FlowDefinitionPort
}

func NewOperacionesService(port ports.FlowDefinitionPort) *FlowDefinitionService {
	return &FlowDefinitionService{port: port}
}

func (s *FlowDefinitionService) Crear(model *models.FlowDefinition) error {

	return s.port.Create(model)
}
func (s *FlowDefinitionService) ObtenerTodos() ([]models.FlowDefinition, error) {
	return s.port.GetAll()
}
func (s *FlowDefinitionService) Actualizar(model *models.FlowDefinition) error {
	return s.port.Update(model)
}
func (s *FlowDefinitionService) ObtenerPorID(id uint) (*models.FlowDefinition, error) {
	return s.port.GetByID(id)
}

func (s *FlowDefinitionService) AutoMigrate() error {
	return s.port.AutoMigrate()
}
