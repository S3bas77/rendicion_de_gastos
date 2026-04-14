package ports

import "GoTest/internal/modules/gastos/domain/models"

type ExpenseRenditionPort interface {
	// Operaciones CRUD básicas
	Create(c *models.ExpenseRendition) error
	Update(c *models.ExpenseRendition) error
	GetAll() ([]*models.ExpenseRendition, error)
	GetByID(id uint) (*models.ExpenseRendition, error)
	GetByIDSolicitud(idSolicutud string) (*models.ExpenseRendition, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)

	// Métodos adicionales heredados de UserPort
	// GetByUserName(username string) (*models.Rol, error)
	// FindByCondition(condition map[string]interface{}) ([]*models.Rol, error)
}
