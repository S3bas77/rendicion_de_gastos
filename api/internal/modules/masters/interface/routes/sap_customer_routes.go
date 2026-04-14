package routes

import (
	"GoTest/internal/config"
	usecase "GoTest/internal/modules/masters/application/usecase"
	repository "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func SapCustomerRoutes(r chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := repository.NewSapCustomerRepository(db)
	service := usecase.NewSapCustomerService(repo)
	handler := rest.NewSapCustomerHandler(service)

	r.Route("/customers", func(r chi.Router) {
		r.Post("/", handler.Create)
		r.Get("/", handler.List)
		r.Get("/{id}", handler.GetByID)
		r.Put("/{id}", handler.Update)
		r.Delete("/{id}", handler.Delete)
	})
}
