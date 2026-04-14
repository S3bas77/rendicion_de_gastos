package usecase

import (
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/modules/gastos/domain/ports"
)

// Alias para acortar
type modelRendicionDetalle = models.RendicionDetalle

type RendicionDetalleService struct {
	api ports.RendicionDetallePort
}

func NewRendicionDetalleService(api ports.RendicionDetallePort) *RendicionDetalleService {
	return &RendicionDetalleService{api: api}
}

// CRUD
func (s *RendicionDetalleService) Create(obj *modelRendicionDetalle) error {
	return s.api.Create(obj)
}

func (s *RendicionDetalleService) Update(obj *modelRendicionDetalle) error {
	return s.api.Update(obj)
}

func (s *RendicionDetalleService) GetAll() ([]*modelRendicionDetalle, error) {
	return s.api.GetAll()
}

func (s *RendicionDetalleService) GetByID(id uint) (*modelRendicionDetalle, error) {
	return s.api.GetByID(id)
}

func (s *RendicionDetalleService) Delete(id uint) error {
	return s.api.Delete(id)
}

func (s *RendicionDetalleService) Exists(id uint) (bool, error) {
	return s.api.Exists(id)
}

// Extras
func (s *RendicionDetalleService) GetByRendicionCabeceraID(cabeceraID uint) ([]*modelRendicionDetalle, error) {
	return s.api.GetByRendicionCabeceraID(cabeceraID)
}

func (s *RendicionDetalleService) FindByCondition(cond map[string]interface{}) ([]*modelRendicionDetalle, error) {
	return s.api.FindByCondition(cond)
}

// Listar por user_created
func (s *RendicionDetalleService) ListByUserCreated(user string) ([]*models.RendicionDetalle, error) {
	return s.api.ListByUserCreated(user)
}

// 🔹 Nuevo: listar por parent_tipo
func (s *RendicionDetalleService) ListByParentTipo(parentTipo string) ([]*models.RendicionDetalle, error) {
	return s.api.ListByParentTipo(parentTipo)
}

// 🔹 Nuevo: listar por user_created + parent_tipo
func (s *RendicionDetalleService) ListByUserAndParent(user, parentTipo string) ([]*models.RendicionDetalle, error) {
	return s.api.ListByUserAndParent(user, parentTipo)
}
