package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"github.com/streadway/amqp"
)

func EmailRoutes(router chi.Router, cfg *config.Config, ch *amqp.Channel, queueName string) {
	handler := rest.NewEmailHandler(ch, queueName)
	router.Post("/send-email", handler.SendEmailHandler)
}
