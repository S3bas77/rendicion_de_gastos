package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/gastos/application/usecase"
	"GoTest/internal/modules/gastos/infrastructure/repository"
	"GoTest/internal/modules/gastos/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ExpenseRenditionDetailRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := repository.NewExpenseRenditionRepository(db)
	service := usecase.NewExpenseRenditionService(repo)
	handler := rest.NewExpenseRenditionHandler(service, cfg)

	router.Get("/rendicion/detalles", handler.List)
	router.Get("/rendicion/detalle/{id}", handler.GetByID)
	router.Post("/rendicion/detalle", handler.Create)
	router.Put("/rendicion/detalle/{id}", handler.Update)
	router.Delete("/rendicion/detalle/{id}", handler.Delete)
}
