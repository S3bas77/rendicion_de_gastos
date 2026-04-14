package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/ports"
	infrastructure "GoTest/internal/modules/adm/infrastructure/externalapi"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
)

func FlowRequestRoutes(router chi.Router, cfg *config.Config, emailSvc usecase.EmailService, cfgProv ports.RedisConfigProvider) {
	kieClient := infrastructure.NewFlowRequestClient()
	service := usecase.NewFlowRequestService(kieClient, emailSvc, cfgProv, cfg)
	handler := rest.NewFlowRequestHandler(service)

	router.Post("/process/request/start", handler.Start)
	router.Get("/process/tasks/group", handler.GetTaskByGroup)
	router.Put("/process/tasks/update/{id}/{status}", handler.UpdateTask)
	router.Put("/process/tasks/update/{id}/{status}/observed", handler.UpdateTaskObserved)
	router.Get("/process/validate/{id}", handler.ValidarSolicitud)
	router.Get("/process/aprobadores/{id}", handler.GetAprobadoresHandler)
	router.Put("/process/solicitudes/{id}/reasignar", handler.ReasignarTareaHandler)
	router.Put("/process/solicitudes/{id}/evento/comentario", handler.ModificarComentarioEventoHandler)
	router.Get("/process/{containerId}/instances/{instanceId}/image", handler.ObtenerImagenInstanciaHandler)
	router.Put("/process/solicitudes/report/reject/{id}", handler.RejectReportHandler)

	router.Post("/process/validate-client", handler.ValidarClienteMonto)

}
