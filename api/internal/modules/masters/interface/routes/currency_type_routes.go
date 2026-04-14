package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func CurrencyTypeRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {

	repo := persistence.NewCurrentTypeRepo(db)
	svc := application.NewCurrencyTypeService(repo)
	h := rest.NewCurrencyTypeHandler(svc)

	router.Route("/currency", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.GetAll)
		r.Get("/{id}", h.GetByID)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})

}
