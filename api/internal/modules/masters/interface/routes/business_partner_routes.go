package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func BusinessPartnerRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := persistence.NewBusinessPartnerRepositoryPG(db)
	service := application.NewBusinessPartnerService(repo)
	handler := rest.NewBusinessPartnerHandler(service, cfg)

	router.Route("/business-partners", func(r chi.Router) {
		r.Post("/", handler.Create)
		r.Get("/", handler.Listar)
		r.Get("/{id}", handler.GetByID)
		//r.Put("/{id}", handler.Update)
		r.Delete("/{id}", handler.Delete)
	})
}
