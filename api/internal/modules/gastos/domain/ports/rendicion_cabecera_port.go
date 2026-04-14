package ports

import "GoTest/internal/modules/gastos/domain/models"

type RendicionCabeceraPort interface {
	// CRUD básico
	Create(c *models.RendicionCabecera) error
	Update(c *models.RendicionCabecera) error
	GetAll() ([]*models.RendicionCabecera, error)
	GetByID(id uint) (*models.RendicionCabecera, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)

	// Búsquedas adicionales
	GetByRequestNumber(requestNumber string) (*models.RendicionCabecera, error)
	FindByCondition(cond map[string]interface{}) ([]*models.RendicionCabecera, error)
}
