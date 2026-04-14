// GoTest/internal/modules/masters/interface/routes/project_routes.go (o donde lo tengas)
package routes

import (
	"GoTest/internal/config"
	projectApp "GoTest/internal/modules/masters/application/usecase"
	projectPersistence "GoTest/internal/modules/masters/infrastructure/repository"

	admPersistence "GoTest/internal/modules/adm/infrastructure/repository"

	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ProjectRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	projectRepo := projectPersistence.NewProjectRepo(db)

	// Repo de parámetros que implementa adm/domain/ports.ParametrosPort
	parametrosRepo := admPersistence.NewParametrosRepository(db)

	// Ahora el service recibe también el port de parámetros
	svc := projectApp.NewProjectService(projectRepo, parametrosRepo)

	h := rest.NewProjectHandler(svc)

	router.Route("/projects", func(r chi.Router) {
		r.Get("/", h.GetAll)
		r.Get("/ucliencode/{sapCode}", h.GetByUClient)
		r.Get("/administrative", h.GetAdministrative)
	})
}
