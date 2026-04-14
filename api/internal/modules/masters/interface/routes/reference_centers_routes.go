// internal/modules/masters/infrastructure/routes/reference_centers_routes.go
package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ReferenceCentersRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := persistence.NewReferenceCentersRepo(db)
	svc := application.NewReferenceCentersService(repo)
	handler := rest.NewReferenceCentersHandler(svc)

	router.Get("/reference-centers", handler.GetAll)
	router.Post("/reference-centers", handler.Create)
	router.Get("/reference-centers/{id}", handler.GetByID)
	router.Put("/reference-centers/{id}", handler.Update)
	router.Delete("/reference-centers/{id}", handler.Delete)
}
