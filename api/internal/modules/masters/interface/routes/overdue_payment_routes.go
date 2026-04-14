package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func OverduePaymentRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {

	repo := persistence.NewOverduePaymentRepo(db)
	svc := application.NewOverduePaymentService(repo)
	h := rest.NewOverduePaymentHandler(svc)

	router.Route("/overdue-payments", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetAll)
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})

}
