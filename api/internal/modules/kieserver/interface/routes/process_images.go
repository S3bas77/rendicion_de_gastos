package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/kieserver/application/usecase"
	kieexternal "GoTest/internal/modules/kieserver/infrastructure/externalapi"
	"GoTest/internal/modules/kieserver/interface/rest"

	"github.com/go-chi/chi/v5"
)

func ProcessImagesRoutes(router chi.Router, cfg *config.Config) {
	kieClient := kieexternal.NewProcessImagesServerAPIClient(cfg)
	processImagesService := usecase.NewProcessImagesService(kieClient)
	processImagesHandler := rest.NewProcessImagesHandler(processImagesService)


	router.Get("/images/processes/instances", processImagesHandler.GetProcessDefinitionImage)
}
