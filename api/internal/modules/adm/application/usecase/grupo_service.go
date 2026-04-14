package usecase

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"errors"
	"strings"
)

var (
	// Se usa cuando ya existe otro grupo con el mismo nombre
	ErrGrupoDuplicado = errors.New("grupo ya existe")
	// Se usa si no inyectaron el puerto de GrupoRol y se intenta borrar
	ErrGrupoRolPortNil = errors.New("grupoRolPort no configurado en GrupoService")
)

// Alias para simplificar referencia
type modelGrupo = models.Grupo

type GrupoService struct {
	api    ports.GrupoPort    // CRUD de grupos
	grRole ports.GrupoRolPort // relaciones grupo_rol
}

// ✅ Constructor con inyección correcta (ambos puertos)
func NewGrupoService(api ports.GrupoPort, grRole ports.GrupoRolPort) *GrupoService {
	return &GrupoService{api: api, grRole: grRole}
}

func (s *GrupoService) GetByID(id uint) (*modelGrupo, error) {
	return s.api.GetByID(id)
}

func (s *GrupoService) Create(obj *modelGrupo) error {
	obj.Nombre = strings.TrimSpace(obj.Nombre)

	// Validar duplicado (case-insensitive en el repo/port)
	exists, err := s.api.ExistsByNombre(obj.Nombre)
	if err != nil {
		return err
	}
	if exists {
		return ErrGrupoDuplicado
	}

	return s.api.Create(obj)
}

func (s *GrupoService) GetAll() ([]*modelGrupo, error) {
	return s.api.GetAll()
}

func (s *GrupoService) Update(obj *modelGrupo) error {
	// Si quieres, puedes normalizar también aquí:
	obj.Nombre = strings.TrimSpace(obj.Nombre)
	// (Opcional) validar duplicado en Update si tu port expone un método con excludeID
	// exists, err := s.api.ExistsByNombreExceptID(obj.Nombre, obj.ID)
	// if err != nil { return err }
	// if exists { return ErrGrupoDuplicado }
	return s.api.Update(obj)
}

func (s *GrupoService) Delete(id uint) error {
	// 1) Limpiar relaciones (grupo_rol)
	if s.grRole == nil {
		// Evita panic si no inyectaron el port
		return ErrGrupoRolPortNil
	}
	if err := s.grRole.DeleteByGrupoID(id); err != nil {
		return err
	}
	// 2) Borrar grupo
	return s.api.Delete(id)
}
