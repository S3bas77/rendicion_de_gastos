package usecase

import (
    "GoTest/internal/modules/gastos/domain/models"
    "GoTest/internal/modules/gastos/domain/ports"
)

// ======= GastoCategoria =======

type modelGastoCategoria = models.GastoCategoria

type GastoCategoriaService struct {
    api ports.GastoCategoriaPort
}

func NewGastoCategoriaService(api ports.GastoCategoriaPort) *GastoCategoriaService {
    return &GastoCategoriaService{api: api}
}

// CRUD básico
func (s *GastoCategoriaService) GetByID(id uint) (*modelGastoCategoria, error) {
    return s.api.GetByID(id)
}

func (s *GastoCategoriaService) GetAll() ([]*modelGastoCategoria, error) {
    return s.api.GetAll()
}

func (s *GastoCategoriaService) Create(obj *modelGastoCategoria) error {
    return s.api.Create(obj)
}

func (s *GastoCategoriaService) Update(obj *modelGastoCategoria) error {
    return s.api.Update(obj)
}

func (s *GastoCategoriaService) Delete(id uint) error {
    return s.api.Delete(id)
}

func (s *GastoCategoriaService) Exists(id uint) (bool, error) {
    return s.api.Exists(id)
}

// Adicionales
func (s *GastoCategoriaService) GetByName(name string) (*modelGastoCategoria, error) {
    return s.api.GetByName(name)
}

func (s *GastoCategoriaService) ExistsByName(name string) (bool, error) {
    return s.api.ExistsByName(name)
}

func (s *GastoCategoriaService) GetActive() ([]*modelGastoCategoria, error) {
    return s.api.GetActive()
}

func (s *GastoCategoriaService) FindByCondition(cond map[string]interface{}) ([]*modelGastoCategoria, error) {
    return s.api.FindByCondition(cond)
}
