package ports

import "GoTest/internal/modules/adm/domain/models"

type FlowDefinitionPort interface {
	GetByID(id uint) (*models.FlowDefinition, error)
	GetByCodeMod(codeMod string ) (*models.FlowDefinition, error)

	Create(credito *models.FlowDefinition) error

	Update(credito *models.FlowDefinition) error

	Delete(id uint) error

	GetAll() ([]models.FlowDefinition, error)

	FindByCondition(condition map[string]interface{}) ([]models.FlowDefinition, error)

	Exists(id uint) (bool, error)
	AutoMigrate() error
}
