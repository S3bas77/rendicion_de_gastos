package routes

import (
	"GoTest/internal/config"
	app "GoTest/internal/modules/reports/application/usecase"
	infra "GoTest/internal/modules/reports/infrastructure/repository"
	rest "GoTest/internal/modules/reports/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func AnalyticsRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := infra.NewEvolutionRepositoryPG(db)
	svc  := app.NewEvolutionService(repo)
	h    := rest.NewEvolutionHandler(svc, cfg)

	router.Route("/analytics", func(r chi.Router) {
		r.Get("/evolution", h.GetEvolution)
		r.Get("/ping", h.Ping) // opcional
	})
}
