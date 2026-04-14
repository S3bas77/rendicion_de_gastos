// internal/modules/adm/interface/routes/rol_router.go
package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	repo "GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func RolRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	rolRepo := repo.NewRolRepository(db)
	rolPermisoRepo := repo.NewRolPermisoRepository(db)
	grupoRolRepo := repo.NewGrupoRolRepository(db) // 👈 nuevo

	service := usecase.NewRolService(rolRepo, rolPermisoRepo, grupoRolRepo)
	handler := rest.NewRolHandler(service, cfg)

	router.Get("/roles", handler.Listar)
	router.Post("/rol", handler.Create)
	router.Get("/rol/{id}", handler.GetByID)
	router.Put("/rol/{id}", handler.Update)
	router.Delete("/rol/{id}", handler.Delete)
}
