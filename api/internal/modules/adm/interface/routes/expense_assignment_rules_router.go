package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	repo "GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ExpenseAssignmentRuleRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	rRepo := repo.NewExpenseAssignmentRuleRepository(db)
	service := usecase.NewExpenseAssignmentRuleService(rRepo)
	handler := rest.NewExpenseAssignmentRuleHandler(service, cfg)

	// Mantengo el patrón plural/singular como en Rol
	router.Get("/expense-assignment-rules", handler.Listar)      // listar todo
	router.Get("/expense-assignment-rule/{id}", handler.GetByID) // obtener por id
}
