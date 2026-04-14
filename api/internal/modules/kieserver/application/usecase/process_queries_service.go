package usecase

import (
	"GoTest/internal/modules/kieserver/domain/models"
	"GoTest/internal/modules/kieserver/domain/ports"
)

type ProcessQueriesService struct {
	api ports.ProcessQueriesServerAPI
}

func NewProcessQueriesService(api ports.ProcessQueriesServerAPI) *ProcessQueriesService {
	return &ProcessQueriesService{api: api}
}

func (s *ProcessQueriesService) ConsultarTasks(status string,apiKey string) (map[string]interface{}, error) {
	return s.api.GetTasksInstancesPotOwners(status ,apiKey)
}
func (s *ProcessQueriesService) GetAllProcessDefinitions(apiKey string) (map[string]interface{}, error) {
	
	return s.api.GetAllProcessDefinitions(apiKey)
}
func (s *ProcessQueriesService) GetProcessInstances(filter models.ProcessQueryFilter,apiKey string) (map[string]interface{}, error) {
	return s.api.GetProcessInstances(filter, apiKey)
}
func (s *ProcessQueriesService) GetTasksInstancesAdmins(status string, apiKey string) (map[string]interface{}, error) {
	return s.api.GetTasksInstancesAdmins(status, apiKey)
}