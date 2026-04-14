package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	rest "GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ExpenseRequestLogRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {

	repo := persistence.NewExpenseRequestLogRepo(db)
	svc := application.NewExpenseRequestLogService(repo)
	h := rest.NewExpenseRequestLogHandler(svc)
	router.Route("/expense-request-logs", func(r chi.Router) {
		r.Get("/", h.GetAll)        // Listar con filtros
		r.Get("/{id}", h.GetByID)   // Obtener por ID
		r.Post("/", h.Create)       // Crear nuevo
		r.Put("/{id}", h.Update)    // Actualizar
		r.Delete("/{id}", h.Delete) // Eliminar
	})
}
