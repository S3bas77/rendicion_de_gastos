package ports

import "GoTest/internal/modules/gastos/domain/models"

// ------- GastoSubcategoria --------

type GastoSubcategoriaPort interface {
    // CRUD básico
    Create(sc *models.GastoSubcategoria) error
    Update(sc *models.GastoSubcategoria) error
    GetAll() ([]*models.GastoSubcategoria, error)
    GetByID(id uint) (*models.GastoSubcategoria, error)
    Delete(id uint) error
    Exists(id uint) (bool, error)

    // Consultas adicionales
    FindByCategoriaID(categoriaID uint) ([]*models.GastoSubcategoria, error)
    FindByCuentaContableID(cuentaID uint) ([]*models.GastoSubcategoria, error)

    // Búsquedas por nombre (el name puede ser NULL en DB; acá se asume no-nulo al consultar)
    GetByNameInCategoria(categoriaID uint, name string) (*models.GastoSubcategoria, error)
    ExistsByNameInCategoria(categoriaID uint, name string) (bool, error)

    GetActiveByCategoriaID(categoriaID uint) ([]*models.GastoSubcategoria, error) // status = 'A'
    FindByCondition(cond map[string]interface{}) ([]*models.GastoSubcategoria, error)

    // Útil cuando quieres devolver con relaciones ya cargadas
    GetByIDWithJoins(id uint) (*models.GastoSubcategoria, error) // Preload(GastoCategoria, CuentaContable)
}
