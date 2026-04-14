package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ExpenseDisbursementRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := persistence.NewExpenseDisbursementRepo(db)
	svc := application.NewExpenseDisbursementService(repo)
	h := rest.NewExpenseDisbursementHandler(svc)

	router.Route("/expense-disbursements", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/{id}", h.GetByID)
		r.Get("/", h.GetAll) // soporta paginación y filtros
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}
