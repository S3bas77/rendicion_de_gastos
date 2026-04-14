package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// SupplierRoutes configura las rutas para el manejo de proveedores (suppliers)
func SupplierRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	// Inicializar repositorio, servicio y handler
	repo := persistence.NewSupplierRepository(db)
	service := application.NewSupplierService(repo)
	handler := rest.NewSupplierHandler(service, cfg)

	// Definir las rutas para los proveedores
	router.Route("/suppliers", func(r chi.Router) {
		r.Post("/", handler.Create)     // Crear un proveedor
		r.Get("/", handler.List)        // Listar todos los proveedores
		r.Get("/{id}", handler.GetByID) // Obtener proveedor por ID
		r.Delete("/{id}", handler.Delete)
		r.Get("/pagined", handler.ListAll)
		r.Put("/{id}", handler.Update) // Upadate proveedor por ID
        r.Get("/exists/{nit}", handler.ExistsByNIT)
	})
}
