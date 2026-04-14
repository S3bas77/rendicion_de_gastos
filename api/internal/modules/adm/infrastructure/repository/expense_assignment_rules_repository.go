package repository

import (
	"GoTest/internal/modules/adm/domain/models" // Asegúrate de que este es el path correcto
	"GoTest/internal/modules/adm/domain/ports"  // Asegúrate de que este es el path correcto
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
	"log"

	"gorm.io/gorm"
)

// repositorio para ExpenseAssignmentRule
type expenseAssignmentRuleRepository struct {
	base persistence.BaseRepository[models.ExpenseAssignmentRule]
	db   *gorm.DB
}

// Nueva instancia del repositorio
func NewExpenseAssignmentRuleRepository(db *gorm.DB) ports.ExpenseAssignmentRulePort {
	return &expenseAssignmentRuleRepository{
		base: *persistence.NewBaseRepository[models.ExpenseAssignmentRule](db),
		db:   db}
}

// Crear una nueva regla de asignación
func (r *expenseAssignmentRuleRepository) Create(rule *models.ExpenseAssignmentRule) error {
	// Validar y crear el objeto en la base de datos
	return r.db.Create(rule).Error
}

// Actualizar una regla de asignación existente
func (r *expenseAssignmentRuleRepository) Update(rule *models.ExpenseAssignmentRule) error {

	// Actualizar el registro en la base de datos
	return r.db.Save(rule).Error
}

// Obtener una regla de asignación por ID
func (r *expenseAssignmentRuleRepository) GetByID(id int) (*models.ExpenseAssignmentRule, error) {
	var rule models.ExpenseAssignmentRule
	if err := r.db.First(&rule, id).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *expenseAssignmentRuleRepository) GetRules(ctx context.Context, filters []filter.FieldSearch) (*models.ExpenseAssignmentRule, error) {
	query := r.db.WithContext(ctx).Model(&models.ExpenseAssignmentRule{})
	// Preloads normales
	query = query.Preload("Group")

	lista, total, err := r.base.ListAllWithQuery(ctx, query, filters, filter.Pagination{Page: 1, PageSize: 1, SortBy: "date_created", SortDesc: true})
	// Aplicás el mismo flow de filtros + paginación
	if err != nil {
		return nil, fmt.Errorf("GetRules listar: %w", err)
	}
	if len(lista) == 0 {
		return nil, fmt.Errorf("GetRules no encontrado: %v", filters)
	}

	log.Printf("GetRules total coincidentes: %d", total)
	return lista[0], nil

}

// Obtener todas las reglas de asignación
func (r *expenseAssignmentRuleRepository) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseAssignmentRule, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.ExpenseAssignmentRule{})
	// Preloads normales
	query = query.
		Preload("Group")

	// Aplicás el mismo flow de filtros + paginación
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)

}

// Obtener todas las reglas de asignación (sin paginación), similar a RolRepo.GetAll()
func (r *expenseAssignmentRuleRepository) GetAll() ([]*models.ExpenseAssignmentRule, error) {
	var list []*models.ExpenseAssignmentRule
	err := r.db.
		Preload("Group").
		Find(&list).Error
	return list, err
}

// Eliminar una regla de asignación por ID
func (r *expenseAssignmentRuleRepository) Delete(id int) error {
	return r.db.Delete(&models.ExpenseAssignmentRule{}, id).Error
}
