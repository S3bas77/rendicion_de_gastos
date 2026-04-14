package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func RegionalesRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {

	repo := persistence.NewRegionalesRepo(db)
	svc := application.NewRegionalesServices(repo)
	handler := rest.NewRegionalesHandler(svc)

	router.Get("/regionales", handler.GetAll)
	router.Post("/regional", handler.Create)
	router.Get("/regional/{id}", handler.GetByID)
	router.Put("/regional/{id}", handler.Update)
	router.Delete("/regional/{id}", handler.Delete)

}
