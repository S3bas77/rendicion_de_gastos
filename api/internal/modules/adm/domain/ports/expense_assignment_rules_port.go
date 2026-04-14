package ports

import (
	"GoTest/internal/modules/adm/domain/models" // Asegúrate de que este es el path correcto
	"GoTest/internal/utils/filter"
	"context"
)

// Interfaz que define las operaciones básicas para el repositorio
type ExpenseAssignmentRulePort interface {
	// Crear una nueva regla de asignación
	Create(rule *models.ExpenseAssignmentRule) error

	// Actualizar una regla de asignación existente
	Update(rule *models.ExpenseAssignmentRule) error

	// Obtener una regla de asignación por su ID
	GetByID(id int) (*models.ExpenseAssignmentRule, error)

	GetRules(ctx context.Context, filters []filter.FieldSearch) (*models.ExpenseAssignmentRule, error)

	// Obtener todas las reglas de asignación
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseAssignmentRule, int64, error)

	GetAll() ([]*models.ExpenseAssignmentRule, error)

	// Eliminar una regla de asignación por su ID
	Delete(id int) error
}
