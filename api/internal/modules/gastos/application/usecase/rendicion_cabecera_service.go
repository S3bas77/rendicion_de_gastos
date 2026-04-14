package usecase

import (
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/modules/gastos/domain/ports"
)

// Alias para acortar
type modelRendicionCabecera = models.RendicionCabecera

type RendicionCabeceraService struct {
	api ports.RendicionCabeceraPort
}

func NewRendicionCabeceraService(api ports.RendicionCabeceraPort) *RendicionCabeceraService {
	return &RendicionCabeceraService{api: api}
}

// CRUD
func (s *RendicionCabeceraService) Create(obj *modelRendicionCabecera) error {
	return s.api.Create(obj)
}

func (s *RendicionCabeceraService) Update(obj *modelRendicionCabecera) error {
	return s.api.Update(obj)
}

func (s *RendicionCabeceraService) GetAll() ([]*modelRendicionCabecera, error) {
	return s.api.GetAll()
}

func (s *RendicionCabeceraService) GetByID(id uint) (*modelRendicionCabecera, error) {
	return s.api.GetByID(id)
}

func (s *RendicionCabeceraService) Delete(id uint) error {
	return s.api.Delete(id)
}

func (s *RendicionCabeceraService) Exists(id uint) (bool, error) {
	return s.api.Exists(id)
}

// Extras
func (s *RendicionCabeceraService) GetByRequestNumber(requestNumber string) (*modelRendicionCabecera, error) {
	return s.api.GetByRequestNumber(requestNumber)
}

func (s *RendicionCabeceraService) FindByCondition(cond map[string]interface{}) ([]*modelRendicionCabecera, error) {
	return s.api.FindByCondition(cond)
}
