package usecase

import (
    "GoTest/internal/modules/gastos/domain/models"
    "GoTest/internal/modules/gastos/domain/ports"
)

// ======= GastoSubcategoria =======

type modelGastoSubcategoria = models.GastoSubcategoria

type GastoSubcategoriaService struct {
    api ports.GastoSubcategoriaPort
}

func NewGastoSubcategoriaService(api ports.GastoSubcategoriaPort) *GastoSubcategoriaService {
    return &GastoSubcategoriaService{api: api}
}

// CRUD básico
func (s *GastoSubcategoriaService) GetByID(id uint) (*modelGastoSubcategoria, error) {
    return s.api.GetByID(id)
}

func (s *GastoSubcategoriaService) GetAll() ([]*modelGastoSubcategoria, error) {
    return s.api.GetAll()
}

func (s *GastoSubcategoriaService) Create(obj *modelGastoSubcategoria) error {
    return s.api.Create(obj)
}

func (s *GastoSubcategoriaService) Update(obj *modelGastoSubcategoria) error {
    return s.api.Update(obj)
}

func (s *GastoSubcategoriaService) Delete(id uint) error {
    return s.api.Delete(id)
}

func (s *GastoSubcategoriaService) Exists(id uint) (bool, error) {
    return s.api.Exists(id)
}

// Adicionales
func (s *GastoSubcategoriaService) FindByCategoriaID(categoriaID uint) ([]*modelGastoSubcategoria, error) {
    return s.api.FindByCategoriaID(categoriaID)
}

func (s *GastoSubcategoriaService) FindByCuentaContableID(cuentaID uint) ([]*modelGastoSubcategoria, error) {
    return s.api.FindByCuentaContableID(cuentaID)
}

func (s *GastoSubcategoriaService) GetByNameInCategoria(categoriaID uint, name string) (*modelGastoSubcategoria, error) {
    return s.api.GetByNameInCategoria(categoriaID, name)
}

func (s *GastoSubcategoriaService) ExistsByNameInCategoria(categoriaID uint, name string) (bool, error) {
    return s.api.ExistsByNameInCategoria(categoriaID, name)
}

func (s *GastoSubcategoriaService) GetActiveByCategoriaID(categoriaID uint) ([]*modelGastoSubcategoria, error) {
    return s.api.GetActiveByCategoriaID(categoriaID)
}

func (s *GastoSubcategoriaService) GetByIDWithJoins(id uint) (*modelGastoSubcategoria, error) {
    return s.api.GetByIDWithJoins(id)
}

func (s *GastoSubcategoriaService) FindByCondition(cond map[string]interface{}) ([]*modelGastoSubcategoria, error) {
    return s.api.FindByCondition(cond)
}
