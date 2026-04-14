package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// DisbursementRoutes configura las rutas para el manejo de desembolsos (disbursements)
func DisbursementRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	// Inicializar repositorio, servicio y handler
	repo := persistence.NewDisbursementRepository(db)
	repoSolicitud := repository.NewRequestRepository(db) // Repositorio para solicitudes
	service := application.NewDisbursementService(repo, repoSolicitud)
	handler := rest.NewDisbursementHandler(service, cfg)

	// Definir las rutas para los desembolsos
	router.Route("/disbursements", func(r chi.Router) {
		r.Post("/", handler.Create)        // Crear un desembolso
		r.Get("/", handler.List)           // Listar todos los desembolsos
		r.Get("/{id}", handler.GetByID)    // Obtener desembolso por ID
		r.Put("/{id}", handler.Update)     // Actualizar desembolso por ID
		r.Delete("/{id}", handler.Delete)  // Eliminar desembolso por ID
		r.Get("/pagined", handler.ListAll) // Listar desembolsos con paginación y filtros
	})
}
