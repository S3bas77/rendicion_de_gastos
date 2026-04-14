package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type BusinessUnitService struct {
	repo ports.BusinessUnitPort
}

func NewBusinessUnitService(repo ports.BusinessUnitPort) *BusinessUnitService {
	return &BusinessUnitService{repo: repo}
}

func (s *BusinessUnitService) Create(bu *models.BusinessUnit) utils.Errors {
	hashed, err := bcrypt.GenerateFromPassword([]byte(bu.Password), bcrypt.DefaultCost)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "error al encriptar contraseña: %w", Description: err.Error()}
	}
	bu.Password = string(hashed)
	err = s.repo.Create(bu)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: Al crear unidad de negocio", Description: err.Error()}
	}
	return utils.Errors{}
}

func (s *BusinessUnitService) GetByID(id int) (*models.BusinessUnit, utils.Errors) {
	businessUnit, err := s.repo.GetByID(id)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Error: unidad de negocio no encontrado", Description: err.Error()}
	}
	businessUnit.Password = ""
	return businessUnit, utils.Errors{}
}

func (s *BusinessUnitService) GetAll() ([]*models.BusinessUnit, utils.Errors) {
	businesUnit, err := s.repo.GetAll()
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Error: al obtener unidades de negocio", Description: err.Error()}
	}
	return businesUnit, utils.Errors{}
}

func (s *BusinessUnitService) Update(bu *models.BusinessUnit) utils.Errors {
	if bu.Status != "A" && bu.Status != "I" {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "status invalido"}
	}
	businessUnit, err := s.repo.GetByID(bu.ID)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: unidad de negocio no encontrado", Description: err.Error()}
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(bu.Password), bcrypt.DefaultCost)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "error al encriptar contraseña: %w", Description: err.Error()}
	}

	bu.ID = businessUnit.ID
	bu.Password = string(hashed)
	err = s.repo.Update(bu)
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: al actualizar la unidad de negocio", Description: err.Error()}
	}
	return utils.Errors{}
}

func (s *BusinessUnitService) Delete(id int) utils.Errors {
	err := s.repo.Delete(id)
	if err != nil {
		if strings.Contains(err.Error(), "23503") {
			return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: El dato que intenta eliminar esta siendo utilizado.", Description: err.Error()}
		}
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Error: al eliminar la unidad de negocio", Description: err.Error()}
	}
	return utils.Errors{}
}
