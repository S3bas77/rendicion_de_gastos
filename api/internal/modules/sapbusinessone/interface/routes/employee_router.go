package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/sapbusinessone/application/usecase"
	"GoTest/internal/modules/sapbusinessone/infrastructure"
	"GoTest/internal/modules/sapbusinessone/interface/rest"

	"github.com/go-chi/chi/v5"
)

func EmployeeRoutes(router chi.Router, cfg *config.Config) {
	client := infrastructure.NewEmployeeClient()
	service := usecase.NewEmployeeService(client)
	handler := rest.NewEmployeeHandler(service)

	router.Get("/empleado/info", handler.GetEmployee)
	router.Get("/beneficiarios", handler.ObtenerBeneficarios)
}
