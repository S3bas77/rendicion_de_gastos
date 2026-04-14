package usecase

import "GoTest/internal/modules/kieserver/domain/ports"

type ProcessImagesService struct {
	api ports.ProcessImagesServerAPI
}

func NewProcessImagesService(api ports.ProcessImagesServerAPI) *ProcessImagesService {
	return &ProcessImagesService{api: api}
}

func (s *ProcessImagesService) GetProcessDefinitionImage(containerId, processId string,apiKey string) ([]byte, error) {
	return s.api.GetProcessDefinitionImage(containerId, processId,apiKey)
}