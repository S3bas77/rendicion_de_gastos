package ports

import (
	"GoTest/internal/modules/masters/domain/models"
)

// BankAccountRepository define las operaciones del repositorio para las cuentas bancarias
type BankAccountRepository interface {
	// Create inserta un nuevo registro de cuenta bancaria
	Create(account *models.BusinessUnitBankAccount) error

	// DeleteByID elimina una cuenta bancaria por ID
	DeleteByID(id uint) error

	// GetByID obtiene una cuenta bancaria por ID
	GetByID(id uint) (*models.BusinessUnitBankAccount, error)

	// GetByAccountNumber obtiene una cuenta bancaria por número de cuenta
	GetByAccountNumber(accountNumber string) (*models.BusinessUnitBankAccount, error)

	// List obtiene todas las cuentas bancarias
	List() ([]models.BusinessUnitBankAccount, error)

	// UpdateByID actualiza una cuenta bancaria por ID
	UpdateByID(account *models.BusinessUnitBankAccount) error

	GetDefaultAccountForUnit(businessUnitID int) (*models.BusinessUnitBankAccount, error)
}
