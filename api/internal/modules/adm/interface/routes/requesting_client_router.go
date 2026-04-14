package routes

import (
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func RequestingClientRoutes(router chi.Router, db *gorm.DB) {

	repository := repository.NewRequestingClientRepository(db)
	service := usecase.NewRequestingClientService(repository)
	handler := rest.NewRequestingClientHandler(service)

	router.Route("/requesting/client", func(r chi.Router) {
		r.Post("/", handler.Create)
		r.Get("/{id}", handler.GetByClientProjectID)
		r.Delete("/{id}", handler.Delete)
	})
}
