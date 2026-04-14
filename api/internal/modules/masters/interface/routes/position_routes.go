package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func PositionRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {

	repo := persistence.NewPositionRepo(db)
	svc := application.NewPositionService(repo)
	h := rest.NewpositionHandler(svc)

	router.Route("/positions", func(r chi.Router) {
		r.Get("/", h.GetAll)
	})

}
