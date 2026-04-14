package usecase

import "GoTest/internal/modules/sapbusinessone/domain/ports"

type ClienteService struct {
	api ports.ClientePort
}

func NewClienteService(api ports.ClientePort) *ClienteService {
	return &ClienteService{api: api}
}

func (s *ClienteService) Cliente() (map[string]interface{}, error) {
	return s.api.GetClient()
}
