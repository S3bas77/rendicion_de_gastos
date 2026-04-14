package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func RolPermisoRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := repository.NewRolPermisoRepository(db)
	service := usecase.NewRolPermisosService(repo)
	handler := rest.NewRolPermisoHandler(service, cfg)

	// CRUD estándar
	router.Get("/rolesPermisos", handler.Listar)
	router.Post("/rolPermiso", handler.Create)
	router.Get("/rolPermiso/{id}", handler.GetByID)
	router.Put("/rolPermiso/{id}", handler.Update)
	router.Delete("/rolPermiso/{id}", handler.Delete)

	router.Get("/rolPermiso/rol/{rol_id}", handler.GetByRolID)
	router.Delete("/rolPermiso/rol/{rol_id}", handler.DeleteByRolID)

}
