package ports

import (
	"GoTest/internal/modules/adm/domain/models"
)

/* type SyncProcessVariablesPort interface {
	GetAllVariables(containerId string, processId string, cfg *config.Config) ([]models.ProcessVariable, error)
	GetVariableByProcessId(idParam string) ([]models.ProcessVariable, error)
	CreateVariable(Body io.ReadCloser) error
	UpdateAllVariable(Body io.ReadCloser) error
	UpdateVariable(Body io.ReadCloser) error
} */

type SyncProcessVariablesPort interface {
	GetAll(condition map[string]interface{}) ([]models.ProcessVariable, error)
	GetByProcessId(condition map[string]interface{}) ([]models.ProcessVariable, error)
	Create(p *models.ProcessVariable) error
	Update(p *models.ProcessVariable) error
}
