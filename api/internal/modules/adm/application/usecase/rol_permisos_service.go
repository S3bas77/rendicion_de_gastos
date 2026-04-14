package usecase

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
)

// Alias de tipo para acortar referencias a RolPermiso
type modelRolPermiso = models.RolPermiso

type RolPermisoService struct {
	api ports.RolPermisoPort
}

func NewRolPermisosService(api ports.RolPermisoPort) *RolPermisoService {
	return &RolPermisoService{api: api}
}

func (s *RolPermisoService) GetByID(id uint) (*modelRolPermiso, error) {
	return s.api.GetByID(id)
}

func (s *RolPermisoService) Create(obj *modelRolPermiso) error {
	return s.api.Create(obj)
}

func (s *RolPermisoService) GetAll() ([]*modelRolPermiso, error) {
	return s.api.GetAll()
}

func (s *RolPermisoService) Update(obj *modelRolPermiso) error {
	return s.api.Update(obj)
}

func (s *RolPermisoService) Delete(id uint) error {
	return s.api.Delete(id)
}

func (s *RolPermisoService) Exists(id uint) (bool, error) {
	return s.api.Exists(id)
}
func (s *RolPermisoService) GetByRolID(id uint) ([]*modelRolPermiso, error) {
	return s.api.GetByRolID(id)
}

func (s *RolPermisoService) DeleteByRolID(id uint) error {
	return s.api.DeleteByRolID(id)
}
