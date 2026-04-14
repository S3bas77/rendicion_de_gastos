package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/gastos/application/usecase"
	"GoTest/internal/modules/gastos/infrastructure/repository"
	"GoTest/internal/modules/gastos/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ExpenseRenditionRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := repository.NewExpenseRenditionRepository(db)
	service := usecase.NewExpenseRenditionService(repo)
	handler := rest.NewExpenseRenditionHandler(service, cfg)

	router.Get("/rendiciones", handler.List)
	router.Get("/rendicion/{id}", handler.GetByID)
	router.Get("/rendicion/solicitud/{id}", handler.GetByIDSolicitud)

	router.Post("/rendicion", handler.Create)
	router.Put("/rendicion/{id}", handler.Update)
	router.Delete("/rendicion/{id}", handler.Delete)
}
