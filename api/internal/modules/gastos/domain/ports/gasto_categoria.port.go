package ports

import "GoTest/internal/modules/gastos/domain/models"

// ------- GastoCategoria --------

type GastoCategoriaPort interface {
    // CRUD básico
    Create(c *models.GastoCategoria) error
    Update(c *models.GastoCategoria) error
    GetAll() ([]*models.GastoCategoria, error)
    GetByID(id uint) (*models.GastoCategoria, error)
    Delete(id uint) error
    Exists(id uint) (bool, error)

    // Consultas adicionales
    GetByName(name string) (*models.GastoCategoria, error)        // UNIQUE en DB
    ExistsByName(name string) (bool, error)
    GetActive() ([]*models.GastoCategoria, error)                 // status = 'A'
    FindByCondition(cond map[string]interface{}) ([]*models.GastoCategoria, error)
}
