package usecase

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
)

// Alias de tipo para acortar referencias a UsuarioGrupo
type modelUsuarioGrupo = models.UsuarioGrupo

type UsuarioGrupoService struct {
	api ports.UsuarioGrupoPort
}

func NewUsuarioGrupoService(api ports.UsuarioGrupoPort) *UsuarioGrupoService {
	return &UsuarioGrupoService{api: api}
}

func (s *UsuarioGrupoService) GetByID(id uint) (*modelUsuarioGrupo, error) {
	return s.api.GetByID(id)
}

func (s *UsuarioGrupoService) Create(obj *modelUsuarioGrupo) error {
	return s.api.Create(obj)
}
func (s *UsuarioGrupoService) GetAll() ([]*modelUsuarioGrupo, error) {
	return s.api.GetAll()
}

func (s *UsuarioGrupoService) GetByUserID(id uint) ([]*modelUsuarioGrupo, error) {
	return s.api.GetByUserID(id, true)
}

func (s *UsuarioGrupoService) GetByUserAndGroup(userID, groupID uint, preload bool) (*modelUsuarioGrupo, error) {
	return s.GetByUserAndGroup(userID, groupID, preload)
}
func (s *UsuarioGrupoService) DeleteByUserID(id uint) error {
	return s.api.DeleteByUserID(id)
}

func (s *UsuarioGrupoService) GetUsuarioConMenosAsignaciones(grupoID uint) (*dto.UsuarioAsignaciones, error) {
	return s.api.GetUsuarioConMenosAsignaciones(grupoID)
}
