package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// ExpenseRequestExecutionRoutes define las rutas para las ejecuciones de solicitudes de gasto
func ExpenseRequestExecutionRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := persistence.NewExpenseRequestExecutionRepo(db)
	svc := application.NewExpenseRequestExecutionService(repo)
	h := rest.NewExpenseRequestExecutionHandler(svc)

	router.Route("/expense-request-executions", func(r chi.Router) {
		r.Get("/", h.GetAll)        // Listado con filtros y paginación
		r.Post("/", h.Create)       // Crear una ejecución
		r.Get("/{id}", h.GetByID)   // Obtener ejecución por ID
		r.Put("/{id}", h.Update)    // Actualizar ejecución
		r.Delete("/{id}", h.Delete) // Eliminar ejecución
	})
}
