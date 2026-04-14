package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/kieserver/application/usecase"
	kieexternal "GoTest/internal/modules/kieserver/infrastructure/externalapi"
	"GoTest/internal/modules/kieserver/interface/rest"

	"github.com/go-chi/chi/v5"
)

func ProcessQueriesRoutes(router chi.Router, cfg *config.Config) {

	kieClient := kieexternal.NewProcessQueriesServerAPIClient()
	taskService := usecase.NewProcessQueriesService(kieClient)
	taskHandler := rest.NewProcessQueriesHandler(taskService)

	router.Get("/processes/queries/definitions", taskHandler.GetAllProcessDefinitions)
	router.Get("/processes/queries/instances", taskHandler.GetProcessInstances)
	router.Get("/tasks/instances/pot-owners", taskHandler.ObtenerTasks)
	router.Get("/tasks/instances/admins", taskHandler.GetTasksInstancesAdmins)
}
