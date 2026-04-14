package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/sapbusinessone/application/usecase"
	"GoTest/internal/modules/sapbusinessone/infrastructure"
	"GoTest/internal/modules/sapbusinessone/interface/rest"

	"github.com/go-chi/chi/v5"
)

func MoraRoutes(router chi.Router, cfg *config.Config) {
	moraClient := infrastructure.NewMoraClient()
	moraService :=usecase.NewMoraService(moraClient)
	moraHandler := rest.NewMoraHandler(moraService)

	router.Get("/mora/cliente", moraHandler.GetMora)
}
