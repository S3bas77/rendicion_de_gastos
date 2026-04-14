package routes

import (
	"GoTest/internal/config"

	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func PermisosRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {

	repository := repository.NewPermisoRepository(db)
	service := usecase.NewPermisoService(repository)
	handler := rest.NewPermisoHandler(service, cfg)

	router.Get("/permisos/user/{username}", handler.GetPermisosByUserName)
	router.Get("/permisos", handler.Listar)
	router.Post("/permiso", handler.Create)
	router.Get("/permiso/{id}", handler.GetByID)
	router.Delete("/permiso/{id}", handler.Delete)
	router.Put("/permiso/{id}", handler.Update)
}
