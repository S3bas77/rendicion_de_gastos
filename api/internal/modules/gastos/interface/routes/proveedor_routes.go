package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/gastos/application/usecase"
	"GoTest/internal/modules/gastos/infrastructure/repository"
	"GoTest/internal/modules/gastos/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ProveedorRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := repository.NewProveedorRepository(db)
	svc := usecase.NewProveedorService(repo)
	handler := rest.NewProveedorHandler(svc, cfg)

	// CRUD
	router.Get("/proveedores", handler.Listar)
	router.Post("/proveedores", handler.Create)
	router.Get("/proveedores/{id}", handler.GetByID)
	router.Put("/proveedores/{id}", handler.Update)
	router.Delete("/proveedores/{id}", handler.Delete)

	// Extras
	router.Get("/proveedores/nit/{nit}", handler.GetByNIT)
	router.Get("/proveedores/exists/{nit}", handler.ExistsByNIT)
	router.Get("/proveedores/search", handler.FindByNombre) // ?q=texto
}
