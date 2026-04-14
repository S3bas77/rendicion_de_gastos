package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func PracticalAreaRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {

	repo := persistence.NewPracticalAreaRepo(db)
	subareaRepo := persistence.NewSubareaRepo(db)
	svc := application.NewPracticalAreaService(repo, subareaRepo)
	h := rest.NewPracticalAreaHandler(svc)

	router.Get("/practical-areas", h.GetAll)         // GET    /api/v1/masters/practical-areas
	router.Post("/practical-areas", h.Create)        // POST   /api/v1/masters/practical-areas
	router.Get("/practical-areas/{id}", h.GetByID)   // GET    /api/v1/masters/practical-areas/4
	router.Put("/practical-areas/{id}", h.Update)    // PUT    /api/v1/masters/practical-areas/4
	router.Delete("/practical-areas/{id}", h.Delete) // DELETE /api/v1/masters/practical-areas/4
}
