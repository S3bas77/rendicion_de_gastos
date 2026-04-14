package ports

import "GoTest/internal/modules/gastos/domain/models"

type CuentaContablePort interface {
    // CRUD básico
    Create(c *models.CuentaContable) error
    Update(c *models.CuentaContable) error
    GetAll() ([]*models.CuentaContable, error)
    GetByID(id uint) (*models.CuentaContable, error)
    Delete(id uint) error
    Exists(id uint) (bool, error)

    // Consultas adicionales
    GetByCode(code string) (*models.CuentaContable, error)
    ExistsByCode(code string) (bool, error)
    FindByCondition(cond map[string]interface{}) ([]*models.CuentaContable, error)
}
