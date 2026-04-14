package usecase

import (
	"strings"

	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
)

type modelRule = models.ExpenseAssignmentRule

type ExpenseAssignmentRuleService struct {
	api ports.ExpenseAssignmentRulePort
}

func NewExpenseAssignmentRuleService(api ports.ExpenseAssignmentRulePort) *ExpenseAssignmentRuleService {
	return &ExpenseAssignmentRuleService{api: api}
}

// === Consultas básicas ===
func (s *ExpenseAssignmentRuleService) GetByID(id int) (*modelRule, error) { return s.api.GetByID(id) }

// 📌 Lo que pediste: listar TODO (sin paginar, formateado como en RolService)
func (s *ExpenseAssignmentRuleService) GetAll() ([]*modelRule, error) {
	// si tu puerto ya tiene GetAll(), úsalo:
	// (ver abajo el repo/port; si no quieres tocar el port, dime y lo adaptamos a ListAll con defaults)
	return s.api.GetAll()
}

// === Mutaciones ===
func (s *ExpenseAssignmentRuleService) Create(obj *modelRule) error {
	obj.TaskName = strings.TrimSpace(obj.TaskName)
	if obj.Status == "" {
		obj.Status = "A"
	}
	return s.api.Create(obj)
}

func (s *ExpenseAssignmentRuleService) Update(obj *modelRule) error {
	obj.TaskName = strings.TrimSpace(obj.TaskName)
	return s.api.Update(obj)
}

func (s *ExpenseAssignmentRuleService) Delete(id int) error { return s.api.Delete(id) }
