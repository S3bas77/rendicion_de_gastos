package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"

	"gorm.io/gorm"
)

type FlowDefinitionRepository struct {
	db *gorm.DB
}

func NewFlowDefinitionRepository(db *gorm.DB) ports.FlowDefinitionPort {
	return &FlowDefinitionRepository{db: db}
}

// AutoMigrate implements ports.SolicitudPort.
func (s *FlowDefinitionRepository) AutoMigrate() error {
	return s.db.AutoMigrate(&models.FlowDefinition{})
}

// Create implements ports.SolicitudPort.
func (s *FlowDefinitionRepository) Create(model *models.FlowDefinition) error {
	return s.db.Create(model).Error
}

// Delete implements ports.SolicitudPort.
func (s *FlowDefinitionRepository) Delete(id uint) error {
	panic("unimplemented")
}

// Exists implements ports.SolicitudPort.
func (s *FlowDefinitionRepository) Exists(id uint) (bool, error) {
	panic("unimplemented")
}

// FindByCondition implements ports.SolicitudPort.
func (s *FlowDefinitionRepository) FindByCondition(condition map[string]interface{}) ([]models.FlowDefinition, error) {
	panic("unimplemented")
}

// GetAll implements ports.SolicitudPort.
func (s *FlowDefinitionRepository) GetAll() ([]models.FlowDefinition, error) {
	var user []models.FlowDefinition
	err := s.db.Find(&user).Error
	return user, err
}

// GetByID implements ports.SolicitudPort.
func (s *FlowDefinitionRepository) GetByID(id uint) (*models.FlowDefinition, error) {
	var c models.FlowDefinition
	if err := s.db.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// Update implements ports.SolicitudPort.
func (s *FlowDefinitionRepository) Update(model *models.FlowDefinition) error {
	return s.db.Save(model).Error
}

// GetByCodeMod implements ports.FlowDefinitionPort.
func (s *FlowDefinitionRepository) GetByCodeMod(codeMod string) (*models.FlowDefinition, error) {
	var obj models.FlowDefinition
	if err := s.db.
		Model(&models.FlowDefinition{}).
		Where("code_mod = ?", codeMod).
		First(&obj).
		Error; err != nil {
		return nil, err
	}
	return &obj, nil
}
