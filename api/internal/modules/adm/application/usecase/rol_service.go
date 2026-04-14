// internal/modules/adm/application/usecase/rol_service.go
package usecase

import (
	"errors"
	"strings"

	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
)

var (
	ErrRolDuplicado      = errors.New("rol ya existe")
	ErrRolPermisoPortNil = errors.New("rolPermisoPort no configurado en RolService")
	ErrRolAsignadoAGrupo = errors.New("no se puede eliminar el rol porque está asignado a uno o más grupos")
)

type modelRol = models.Rol

type RolService struct {
	api        ports.RolPort        // CRUD de roles
	rolPermiso ports.RolPermisoPort // relaciones rol_permiso
	grupoRol   ports.GrupoRolPort   // relaciones grupo_rol (para saber si el rol está asignado)
}

func NewRolService(api ports.RolPort, rolPermiso ports.RolPermisoPort, grupoRol ports.GrupoRolPort) *RolService {
	return &RolService{api: api, rolPermiso: rolPermiso, grupoRol: grupoRol}
}

func (s *RolService) GetByID(id uint) (*modelRol, error) { return s.api.GetByID(id) }
func (s *RolService) GetAll() ([]*modelRol, error)       { return s.api.GetAll() }

func (s *RolService) Create(obj *modelRol) error {
	obj.Nombre = strings.TrimSpace(obj.Nombre)

	exists, err := s.api.ExistsByNombre(obj.Nombre)
	if err != nil {
		return err
	}
	if exists {
		return ErrRolDuplicado
	}
	return s.api.Create(obj)
}

func (s *RolService) Update(obj *modelRol) error {
	return s.api.Update(obj)
}

// 🔴 Borrar: bloquear si está asignado a grupo; luego rol_permiso → rol
func (s *RolService) Delete(id uint) error {
	// 0) ¿El rol está asignado a algún grupo?
	if s.grupoRol == nil {
		return ErrGrupoRolPortNil
	}
	assigned, err := s.grupoRol.ExistsByRolID(id)
	if err != nil {
		return err
	}
	if assigned {
		return ErrRolAsignadoAGrupo
	}

	// 1) limpiar relaciones en rol_permiso
	if s.rolPermiso == nil {
		return ErrRolPermisoPortNil
	}
	if err := s.rolPermiso.DeleteByRolID(id); err != nil {
		return err
	}

	// 2) borrar el rol
	return s.api.Delete(id)
}
