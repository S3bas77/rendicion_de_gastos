package ports

import "GoTest/internal/modules/adm/domain/models"

type TaskInputOutputPort interface {
	GetByID(id uint) (*models.TaskInputsOutputs, error)
	GetAll(condition map[string]interface{}) ([]models.TaskInputsOutputs, error)
	GetByProcessId(condition map[string]interface{}) ([]models.TaskInputsOutputs, error)
	GetByTaskNameProcessId(map[string]interface{}) ([]models.TaskInputsOutputs, error)
	Create(p *models.TaskInputsOutputs) error
	Update(p *models.TaskInputsOutputs) error
	Exists(id uint) (bool, error)
}
