package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/kieserver/application/usecase"
	kieexternal "GoTest/internal/modules/kieserver/infrastructure/externalapi"
	"GoTest/internal/modules/kieserver/interface/rest"

	"github.com/go-chi/chi/v5"
)

func ProcessInstancesRoutes(router chi.Router, cfg *config.Config) {
	kieClient := kieexternal.NewProcessInstancesServerAPIClient()
	processInstancesService := usecase.NewProcessInstancesService(kieClient)
	processInstancesHandler := rest.NewProcessInstancesHandler(processInstancesService)


	router.Post("/processes/instances/start", processInstancesHandler.StartProcess)
	router.Post("/processes/instances/correlation/start", processInstancesHandler.StartProcessWithCorrelation)
	router.Get("/processes/instance", processInstancesHandler.GetProcessInstance)
	router.Get("/processes/instances", processInstancesHandler.GetProcessInstances)
	router.Get("/processes/instances/variables", processInstancesHandler.GetVariables)
}
