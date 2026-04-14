package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/kieserver/application/usecase"
	kieexternal "GoTest/internal/modules/kieserver/infrastructure/externalapi"
	"GoTest/internal/modules/kieserver/interface/rest"

	"github.com/go-chi/chi/v5"
)

func ProcessAndTaskDefinitiosRoutes(router chi.Router, cfg *config.Config) {

	kieClient := kieexternal.NewProcessAndTaskDefinitionsServerAPIClient()
	service := usecase.NewProcessAndTaskDefinitionsService(kieClient)
	handler := rest.NewProcessAndTaskDefinitionsHandler(service)

	router.Get("/processes/definitions/tasks/users", handler.GetProcessDefinitionInfo)

}
