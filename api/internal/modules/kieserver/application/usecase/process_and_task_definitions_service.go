package usecase

import "GoTest/internal/modules/kieserver/domain/ports"

type ProcessAndTaskDefinitionsService struct {
	api ports.ProcessAndTaskDefinitionsServiceAPI
}

func NewProcessAndTaskDefinitionsService(api ports.ProcessAndTaskDefinitionsServiceAPI) *ProcessAndTaskDefinitionsService {
	return &ProcessAndTaskDefinitionsService{api: api}
}

func (s *ProcessAndTaskDefinitionsService) GetProcessDefinitionInfo(containerId, processId string,apikey string) (map[string]interface{}, error) {
	return s.api.GetProcessDefinitionInfo(containerId, processId,apikey)
}
// GetUserTaskInputMappings implements ports.ProcessAndTaskDefinitionsServiceAPI.
func (s *ProcessAndTaskDefinitionsService) GetUserTaskInputMappings(containerId string, processId string, taskName string,apikey string) (map[string]interface{}, error) {
	return s.api.GetUserTaskInputMappings(containerId, processId,apikey)
}

// GetUserTaskOutputMappings implements ports.ProcessAndTaskDefinitionsServiceAPI.
func (s *ProcessAndTaskDefinitionsService) GetUserTaskOutputMappings(containerId string, processId string, taskName string,apikey string) (map[string]interface{}, error) {
	return s.api.GetUserTaskOutputMappings(containerId, processId,apikey)
}