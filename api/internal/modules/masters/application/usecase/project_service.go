// GoTest/internal/modules/masters/application/usecase/project_service.go
package application

import (
	admports "GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils"
	"fmt"
	"strings"
)

type ProjectService struct {
	repo           ports.ProjectPort
	parametrosPort admports.ParametrosPort
}

func NewProjectService(repo ports.ProjectPort, parametrosPort admports.ParametrosPort) *ProjectService {
	return &ProjectService{
		repo:           repo,
		parametrosPort: parametrosPort,
	}
}

func (s *ProjectService) GetAll() ([]*models.Project, error) {
	return s.repo.GetAll()
}

func (s *ProjectService) GetByUClient(uClient string) ([]*models.Project, utils.Errors) {
	result, err := s.repo.GetByUClient(uClient)
	if err != nil {
		return nil, utils.Errors{
			ErrorApp:    true,
			Status:      400,
			Message:     "Error al obtener proyectos",
			Description: err.Error(),
		}
	}
	return result, utils.Errors{}
}

// === helper: lee los códigos de cliente administrativos desde parámetros ===

func (s *ProjectService) getAdministrativeClientCodes() ([]string, error) {
	// Usa el código de parámetro que definas en tu tabla
	const codigoParametro = "PROJECTS_ADMIN_CLIENTS"

	param, err := s.parametrosPort.GetByCodigo(codigoParametro)
	if err != nil {
		return nil, fmt.Errorf("no se pudo obtener parámetro %s: %w", codigoParametro, err)
	}

	// AJUSTA ESTE CAMPO al nombre real de tu modelo:
	// puede ser Valor, Value, ParamValue, etc.
	raw := strings.TrimSpace(param.Valor)
	if raw == "" {
		return nil, fmt.Errorf("parámetro %s tiene valor vacío", codigoParametro)
	}

	parts := strings.Split(raw, ",")
	codes := make([]string, 0, len(parts))
	for _, p := range parts {
		c := strings.TrimSpace(p)
		if c != "" {
			codes = append(codes, c)
		}
	}

	if len(codes) == 0 {
		return nil, fmt.Errorf("parámetro %s no contiene códigos válidos", codigoParametro)
	}

	return codes, nil
}

// === método usado por el handler /masters/projects/administrative ===

func (s *ProjectService) GetAdministrative() ([]*models.Project, utils.Errors) {
	codes, perr := s.getAdministrativeClientCodes()
	if perr != nil {
		return nil, utils.Errors{
			ErrorApp:    true,
			Status:      500,
			Message:     "Error al obtener parámetros de proyectos administrativos",
			Description: perr.Error(),
		}
	}

	result, err := s.repo.GetAdministrative(codes)
	if err != nil {
		return nil, utils.Errors{
			ErrorApp:    true,
			Status:      500,
			Message:     "Error al obtener proyectos administrativos",
			Description: err.Error(),
		}
	}

	return result, utils.Errors{}
}
