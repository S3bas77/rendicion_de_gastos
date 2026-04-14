package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/kieserver/application"
	"GoTest/internal/modules/kieserver/infrastructure"
	"GoTest/internal/modules/kieserver/interface/rest"

	"github.com/go-chi/chi/v5"
)

func StartRequestRoutes(router chi.Router, cfg *config.Config) {
	kieClient := infrastructure.NewRequestClient()
	service := application.NewRequestService(kieClient)
	handler := rest.NewStartRequestHandler(service)

	router.Post("/process/request/start", handler.Start)
	router.Get("/process/tasks/group", handler.GetTaskByGroup)
	router.Put("/process/tasks/update", handler.UpdateTask)
}
