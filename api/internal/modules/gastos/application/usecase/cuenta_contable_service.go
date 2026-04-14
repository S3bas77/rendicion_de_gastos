package usecase

import (
    "GoTest/internal/modules/gastos/domain/models"
    "GoTest/internal/modules/gastos/domain/ports"
)

// Alias para acortar referencias
type modelCuentaContable = models.CuentaContable

type CuentaContableService struct {
    api ports.CuentaContablePort
}

func NewCuentaContableService(api ports.CuentaContablePort) *CuentaContableService {
    return &CuentaContableService{api: api}
}

// CRUD básico
func (s *CuentaContableService) GetByID(id uint) (*modelCuentaContable, error) {
    return s.api.GetByID(id)
}

func (s *CuentaContableService) GetAll() ([]*modelCuentaContable, error) {
    return s.api.GetAll()
}

func (s *CuentaContableService) Create(obj *modelCuentaContable) error {
    return s.api.Create(obj)
}

func (s *CuentaContableService) Update(obj *modelCuentaContable) error {
    return s.api.Update(obj)
}

func (s *CuentaContableService) Delete(id uint) error {
    return s.api.Delete(id)
}

func (s *CuentaContableService) Exists(id uint) (bool, error) {
    return s.api.Exists(id)
}

// Métodos adicionales
func (s *CuentaContableService) GetByCode(code string) (*modelCuentaContable, error) {
    return s.api.GetByCode(code)
}

func (s *CuentaContableService) ExistsByCode(code string) (bool, error) {
    return s.api.ExistsByCode(code)
}

func (s *CuentaContableService) FindByCondition(cond map[string]interface{}) ([]*modelCuentaContable, error) {
    return s.api.FindByCondition(cond)
}
