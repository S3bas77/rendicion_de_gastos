package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/sapbusinessone/application/usecase"
	"GoTest/internal/modules/sapbusinessone/infrastructure"
	"GoTest/internal/modules/sapbusinessone/interface/rest"

	"github.com/go-chi/chi/v5"
)

func ClienteRoutes(router chi.Router, cfg *config.Config) {
	client := infrastructure.NewClienteClient()
	service := usecase.NewClienteService(client)
	handler := rest.NewClientHandler(service)

	router.Get("/cliente/info", handler.GetCliente)
}
