package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ExpenseRequestModificationRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := persistence.NewExpenseRequestModificationRepository(db)
	svc := application.NewExpenseRequestModificationService(repo)
	h := rest.NewExpenseRequestModificationHandler(svc)

	router.Route("/expense-request-modifications", func(r chi.Router) {
		r.Get("/", h.GetAll)        // Listado con filtros y paginación
		r.Post("/", h.Create)       // Crear una ejecución
		r.Get("/{id}", h.GetByID)   // Obtener ejecución por ID
		r.Put("/{id}", h.Update)    // Actualizar ejecución
		r.Delete("/{id}", h.Delete) // Eliminar ejecución
	})
}
