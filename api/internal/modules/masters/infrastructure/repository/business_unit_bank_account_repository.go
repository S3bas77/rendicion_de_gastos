package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"fmt"

	"gorm.io/gorm"
)

type bankAccountRepo struct {
	db *gorm.DB
}

// Constructor: retorna una implementación concreta del repositorio
func NewBankAccountRepositoryPG(db *gorm.DB) ports.BankAccountRepository {
	return &bankAccountRepo{db: db}
}

// Create inserta un nuevo registro en la tabla
func (r *bankAccountRepo) Create(account *models.BusinessUnitBankAccount) error {
	return r.db.Create(account).Error
}

// DeleteByID elimina un registro por ID
func (r *bankAccountRepo) DeleteByID(id uint) error {
	return r.db.Delete(&models.BusinessUnitBankAccount{}, id).Error
}

// GetByID obtiene un registro por ID
func (r *bankAccountRepo) GetByID(id uint) (*models.BusinessUnitBankAccount, error) {
	var account models.BusinessUnitBankAccount
	if err := r.db.Preload("CurrencyType").Preload("BusinessUnit").First(&account, id).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// GetByAccountNumber retorna un registro por número de cuenta
func (r *bankAccountRepo) GetByAccountNumber(accountNumber string) (*models.BusinessUnitBankAccount, error) {
	var account models.BusinessUnitBankAccount
	if err := r.db.Preload("CurrencyType").Preload("BusinessUnit").First(&account, "account_number = ?", accountNumber).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// List retorna todos los registros
func (r *bankAccountRepo) List() ([]models.BusinessUnitBankAccount, error) {
	var list []models.BusinessUnitBankAccount
	err := r.db.Preload("CurrencyType").Preload("BusinessUnit").Find(&list).Error
	return list, err
}

// UpdateByID actualiza un registro por ID
func (r *bankAccountRepo) UpdateByID(account *models.BusinessUnitBankAccount) error {
	return r.db.Save(account).Error
}

func (r *bankAccountRepo) GetDefaultAccountForUnit(businessUnitID int) (*models.BusinessUnitBankAccount, error) {
	var cuenta models.BusinessUnitBankAccount
	err := r.db.Where("business_unit_id = ? AND is_default = true", businessUnitID).First(&cuenta).Error
	if err == nil {
		return &cuenta, nil
	}

	// Si no hay default, tomar la primera cuenta activa
	err = r.db.Where("business_unit_id = ? AND status = 'A'", businessUnitID).
		Order("id ASC").First(&cuenta).Error
	if err != nil {
		return nil, fmt.Errorf("la unidad de negocio %d no tiene ninguna cuenta bancaria activa", businessUnitID)
	}
	return &cuenta, nil
}
