package usecase

import "GoTest/internal/modules/sapbusinessone/domain/ports"

type EmployeeService struct {
	api ports.EmployeePort
}

func NewEmployeeService(api ports.EmployeePort) *EmployeeService {
	return &EmployeeService{api: api}
}

func (s *EmployeeService) Employee() (map[string]interface{}, error) {
	return s.api.GetEmployee()
}
