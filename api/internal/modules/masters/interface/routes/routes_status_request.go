package routes

import (
	"GoTest/internal/config"
	usecase "GoTest/internal/modules/masters/application/usecase"
	repository "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func StatusRequestRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := repository.NewStatusRequestRepository(db)
	service := usecase.NewStatusRequestService(repo)
	handler := rest.NewStatusRequestHandler(service)

	router.Route("/status-requests", func(r chi.Router) {
		r.Post("/", handler.Create)
		r.Get("/", handler.List)
		r.Get("/{id}", handler.GetByID)
		r.Get("/orden/{orden}", handler.GetByOrder)
		r.Put("/{id}", handler.Update)
		r.Delete("/{id}", handler.Delete)
	})
}
