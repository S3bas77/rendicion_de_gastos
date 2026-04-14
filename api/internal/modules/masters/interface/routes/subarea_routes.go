package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func SubareaRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {

	repo := persistence.NewSubareaRepo(db)
	svc := application.NewSubareaService(repo)
	h := rest.NewSubareaHandler(svc)

	router.Get("/subareas", h.GetAll)         // GET    /api/v1/masters/subareas
	router.Post("/subareas", h.Create)        // POST   /api/v1/masters/subareas
	router.Get("/subareas/{id}", h.GetByID)   // GET    /api/v1/masters/subareas/4
	router.Put("/subareas", h.Update)    // PUT    /api/v1/masters/subareas
	router.Delete("/subareas/{id}", h.Delete) // DELETE /api/v1/masters/subareas/4
}
