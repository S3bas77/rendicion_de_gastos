package usecase

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
)

// Alias de tipo para simplificar
type modelPermiso = models.Permiso

type PermisoService struct {
	api ports.PermisoPort
}

// Constructor
func NewPermisoService(api ports.PermisoPort) *PermisoService {
	return &PermisoService{api: api}
}

// Obtener permiso por ID
func (s *PermisoService) GetByID(id uint) (*modelPermiso, error) {
	return s.api.GetByID(id)
}

// Crear nuevo permiso
func (s *PermisoService) Create(obj *modelPermiso) error {
	return s.api.Create(obj)
}

// Obtener todos los permisos
func (s *PermisoService) GetAll() ([]*modelPermiso, error) {
	return s.api.GetAll()
}

// Obtener permisos por nombre de usuario
func (s *PermisoService) GetPermisos(username string) ([]*modelPermiso, error) {
	return s.api.GetPermisos(username)
}

// Actualizar permiso por ID
func (s *PermisoService) UpdateByID(obj *modelPermiso) error {
	return s.api.Update(obj)
}

// Eliminar permiso por ID
func (s *PermisoService) DeleteByID(id uint) error {
	return s.api.Delete(id)
}
