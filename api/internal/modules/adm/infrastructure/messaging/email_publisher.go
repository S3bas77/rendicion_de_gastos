package rabbitmq

import (
	"encoding/json"
	"log"

	"github.com/streadway/amqp"
)

// PublishEmailMessage envía un mensaje a la cola de RabbitMQ
func PublishEmailMessage(ch *amqp.Channel, queueName string, email CorreoSend) error {
	// Convertir mensaje a JSON
	messageBody, err := json.Marshal(email)
	if err != nil {
		return err
	}

	// Publicar mensaje en la cola
	err = ch.Publish(
		"",        // Exchange (vacío para enviar a la cola directamente)
		queueName, // Routing key (nombre de la cola)
		false,     // Mandatory
		false,     // Immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        messageBody,
		},
	)

	if err != nil {
		return err
	}

	log.Printf("📩 Mensaje enviado a la cola: %s con datos: %+v", queueName, email)
	return nil
}
