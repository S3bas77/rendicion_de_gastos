package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils"
	"strings"
)

type BankAccountService struct {
	repo ports.BankAccountRepository
}

func NewBankAccountService(repo ports.BankAccountRepository) *BankAccountService {
	return &BankAccountService{repo: repo}
}

func (s *BankAccountService) Create(ba *models.BusinessUnitBankAccount) utils.Errors {
	// Validación de los campos
	if ba.AccountNumber == "" || ba.BankName == "" || ba.AccountType == "" {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Campos requeridos son inválidos o están vacíos"}
	}

	// Guardar en el repositorio
	err := s.repo.Create(ba)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: al crear cuenta bancaria", Description: err.Error()}
	}
	return utils.Errors{}
}

// GetByID obtiene una cuenta bancaria por ID
func (s *BankAccountService) GetByID(id int) (*models.BusinessUnitBankAccount, utils.Errors) {
	bankAccount, err := s.repo.GetByID(uint(id))
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Error: cuenta bancaria no encontrada", Description: err.Error()}
	}
	return bankAccount, utils.Errors{}
}

// GetAll obtiene todas las cuentas bancarias
func (s *BankAccountService) GetAll() ([]models.BusinessUnitBankAccount, utils.Errors) {
	bankAccounts, err := s.repo.List()
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Error: al obtener las cuentas bancarias", Description: err.Error()}
	}
	return bankAccounts, utils.Errors{}
}

// Update actualiza los datos de una cuenta bancaria
func (s *BankAccountService) Update(ba *models.BusinessUnitBankAccount) utils.Errors {
	// Validación de campos
	if ba.AccountNumber == "" || ba.BankName == "" || ba.AccountType == "" {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Campos requeridos son inválidos o están vacíos"}
	}

	// Verificar si la cuenta bancaria existe antes de actualizar
	existingAccount, err := s.repo.GetByID(uint(ba.ID))
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: cuenta bancaria no encontrada", Description: err.Error()}
	}

	// Actualizar los valores de la cuenta
	ba.ID = existingAccount.ID
	err = s.repo.UpdateByID(ba)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: al actualizar la cuenta bancaria", Description: err.Error()}
	}
	return utils.Errors{}
}

// Delete elimina una cuenta bancaria
func (s *BankAccountService) Delete(id int) utils.Errors {
	err := s.repo.DeleteByID(uint(id))
	if err != nil {
		if strings.Contains(err.Error(), "23503") {
			return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: la cuenta bancaria está siendo utilizada y no puede ser eliminada.", Description: err.Error()}
		}
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: al eliminar la cuenta bancaria", Description: err.Error()}
	}
	return utils.Errors{}
}
