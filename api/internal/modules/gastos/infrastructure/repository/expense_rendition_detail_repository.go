package repository

import (
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/modules/gastos/domain/ports"

	"gorm.io/gorm"
)

type modelExpenseRenditionDetail = models.ExpenseRenditionDetail

// expenseRenditionDetailRepository implementa ports.ExpenseRenditionDetailPort usando GORM.
type expenseRenditionDetailRepository struct {
	db *gorm.DB
}

// NewExpenseRenditionDetailRepository crea una nueva instancia de ExpenseRenditionDetailPort.
func NewExpenseRenditionDetailRepository(db *gorm.DB) ports.ExpenseRenditionDetailPort {
	return &expenseRenditionDetailRepository{db: db}
}

func (r *expenseRenditionDetailRepository) Create(obj *modelExpenseRenditionDetail) error {
	return r.db.Create(obj).Error
}

func (r *expenseRenditionDetailRepository) Update(obj *modelExpenseRenditionDetail) error {
	return r.db.Save(obj).Error
}

func (r *expenseRenditionDetailRepository) GetAll() ([]*modelExpenseRenditionDetail, error) {
	var lista []*modelExpenseRenditionDetail
	err := r.db.Find(&lista).Error
	return lista, err
}

func (r *expenseRenditionDetailRepository) GetByID(id uint) (*modelExpenseRenditionDetail, error) {
	var obj modelExpenseRenditionDetail
	err := r.db.First(&obj, id).Error
	if err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *expenseRenditionDetailRepository) Delete(id uint) error {
	return r.db.Delete(&modelExpenseRenditionDetail{}, id).Error
}

func (r *expenseRenditionDetailRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelExpenseRenditionDetail{}).
		Where("id = ?", id).
		Count(&count).Error
	return count > 0, err
}
