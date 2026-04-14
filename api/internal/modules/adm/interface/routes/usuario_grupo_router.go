package routes

import (
	"GoTest/internal/config"

	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func UsuarioGrupoRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {

	repository := repository.NewUsuarioGrupoRepository(db)
	service := usecase.NewUsuarioGrupoService(repository)
	handler := rest.NewUsuarioGrupoHandler(service, cfg)

	router.Get("/usuarioGrupos", handler.Listar)
	router.Post("/usuarioGrupo", handler.CreateUser)
	router.Get("/usuarioGrupos/usuario/{usuario_id}", handler.GetByUsuarioID)
	router.Delete("/usuarioGrupos/usuario/{usuario_id}", handler.DeleteByUsuarioID)
	router.Get("/usuarioGrupos/menosAsignaciones/{grupo_id}", handler.GetUsuarioConMenosAsignaciones)
}
