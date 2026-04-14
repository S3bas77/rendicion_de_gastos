package repository

import (
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/modules/gastos/domain/ports"

	"gorm.io/gorm"
)

// Alias de tipo para ExpenseRendition
type modelExpenseRendition = models.ExpenseRendition

// expenseRenditionRepository implementa ports.ExpenseRenditionPort usando GORM.
type expenseRenditionRepository struct {
	db *gorm.DB
}

// NewExpenseRenditionRepository crea una nueva instancia de ExpenseRenditionPort.
func NewExpenseRenditionRepository(db *gorm.DB) ports.ExpenseRenditionPort {
	return &expenseRenditionRepository{db: db}
}

// Create inserta una nueva rendición de gastos.
func (r *expenseRenditionRepository) Create(obj *modelExpenseRendition) error {
	return r.db.Create(obj).Error
}

// Update actualiza una rendición existente.
func (r *expenseRenditionRepository) Update(obj *modelExpenseRendition) error {
	return r.db.Save(obj).Error
}

// GetAll devuelve todas las rendiciones.
func (r *expenseRenditionRepository) GetAll() ([]*modelExpenseRendition, error) {
	var lista []*modelExpenseRendition
	err := r.db.Find(&lista).Error
	return lista, err
}

func (r *expenseRenditionRepository) GetByIDSolicitud(idSolicutud string) (*modelExpenseRendition, error) {
	var obj modelExpenseRendition
	err := r.db.First(&obj, "request_number_id = ?", idSolicutud).Error
	if err != nil {
		return nil, err
	}
	return &obj, nil
}

// GetByID busca una rendición por su ID.
func (r *expenseRenditionRepository) GetByID(id uint) (*modelExpenseRendition, error) {
	var obj modelExpenseRendition
	err := r.db.First(&obj, id).Error
	if err != nil {
		return nil, err
	}
	return &obj, nil
}

// Delete elimina una rendición por su ID.
func (r *expenseRenditionRepository) Delete(id uint) error {
	return r.db.Delete(&modelExpenseRendition{}, id).Error
}

// Exists verifica si existe una rendición con el ID dado.
func (r *expenseRenditionRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelExpenseRendition{}).
		Where("id = ?", id).
		Count(&count).Error
	return count > 0, err
}
