package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/modules/adm/interface/rest"
	"github.com/go-chi/chi/v5"
)

func RequestEmailRoutes(router chi.Router, cfg *config.Config, emailSvc usecase.EmailService, cfgProv ports.RedisConfigProvider) {
	// Repositorios y servicios para la funcionalidad de envío de correos electrónicos
	emailService := usecase.NewRequestEmailService(emailSvc, cfgProv, cfg)

	// Crear handler para la gestión de correos electrónicos
	emailHandler := rest.NewRequestEmailHandler(emailService, cfg)

	// Definir ruta para enviar notificación de tarea por correo
	router.Get("/send-task-email/{idSolicitud}/{tipo}/{message}", emailHandler.SendTaskNotification)
	router.Post("/send-expiration-notification", emailHandler.SendExpirationNotification)
}
