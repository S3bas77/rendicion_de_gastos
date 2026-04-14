package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/kieserver/application/usecase"
	kieexternal "GoTest/internal/modules/kieserver/infrastructure/externalapi"
	"GoTest/internal/modules/kieserver/interface/rest"

	"github.com/go-chi/chi/v5"
)

func TaskInstancesRoutes(router chi.Router, cfg *config.Config) {
	kieClient := kieexternal.NewTaskInstancesServerAPIClient(cfg)
	taskService := usecase.NewTaskInstancesService(kieClient)
	taskHandler := rest.NewTaskInstancesHandler(taskService)

	router.Get("/tasks/instances", taskHandler.GetTaskInstance)
	router.Put("/tasks/states", taskHandler.UpdateStates)
}
