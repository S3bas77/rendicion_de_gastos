package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func GrupoRolRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := repository.NewGrupoRolRepository(db)
	service := usecase.NewGrupoRolService(repo)
	handler := rest.NewGrupoRolHandler(service, cfg)

	router.Get("/grupoRoles", handler.Listar)
	router.Post("/grupoRol", handler.Create)
	router.Get("/grupoRol/{id}", handler.GetByID)
	router.Put("/grupoRol/{id}", handler.Update)
	router.Delete("/grupoRol/{id}", handler.Delete)

	router.Get("/grupoRol/grupo/{grupo_id}", handler.GetByGrupoID)
	router.Delete("/grupoRol/grupo/{grupo_id}", handler.DeleteByGrupoID)
}
