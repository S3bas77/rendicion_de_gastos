package usecase

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
)

// Alias de tipo para acortar referencias a GrupoRol
type modelGrupoRol = models.GrupoRol

type GrupoRolService struct {
	api ports.GrupoRolPort
}

func NewGrupoRolService(api ports.GrupoRolPort) *GrupoRolService {
	return &GrupoRolService{api: api}
}

func (s *GrupoRolService) GetByID(id uint) (*modelGrupoRol, error) {
	return s.api.GetByID(id)
}

func (s *GrupoRolService) Create(obj *modelGrupoRol) error {
	return s.api.Create(obj)
}

func (s *GrupoRolService) GetAll() ([]*modelGrupoRol, error) {
	return s.api.GetAll()
}

func (s *GrupoRolService) Update(obj *modelGrupoRol) error {
	return s.api.Update(obj)
}

func (s *GrupoRolService) Delete(id uint) error {
	return s.api.Delete(id)
}

func (s *GrupoRolService) Exists(id uint) (bool, error) {
	return s.api.Exists(id)
}

func (s *GrupoRolService) GetByGrupoID(id uint) ([]*modelGrupoRol, error) {
	return s.api.GetByGrupoID(id)
}

func (s *GrupoRolService) DeleteByGrupoID(id uint) error {
	return s.api.DeleteByGrupoID(id)
}
