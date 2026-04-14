package usecase

import "GoTest/internal/modules/sapbusinessone/domain/ports"

type MoraService struct {
	api ports.MoraServicePort
}

func NewMoraService(api ports.MoraServicePort) *MoraService {
	return &MoraService{api: api}
}

func (s *MoraService) Mora() ([]map[string]interface{}, error) {
	return s.api.GetMoraClient()
}
