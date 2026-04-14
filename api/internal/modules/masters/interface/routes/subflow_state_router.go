package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// SubflowStateRoutes configura las rutas para el manejo de estados de subflujo (subflowStates)
func SubflowStateRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	// Inicializar repositorio, servicio y handler
	repo := persistence.NewSubflowStateRepository(db)
	service := application.NewSubflowStateService(repo)
	handler := rest.NewSubflowStateHandler(service, cfg)

	// Definir las rutas para los estados de subflujo
	router.Route("/subflowstates", func(r chi.Router) {
		r.Post("/", handler.Create)     // Crear un estado de subflujo
		r.Get("/", handler.List)        // Listar todos los estados de subflujo
		r.Get("/{id}", handler.GetByID) // Obtener estado de subflujo por ID
		r.Put("/{id}", handler.Update)  // Actualizar estado de subflujo por ID

		r.Delete("/{id}", handler.Delete)  // Eliminar estado de subflujo por ID
		r.Get("/pagined", handler.ListAll) // Listar estados de subflujo con paginación y filtros
	})
}
