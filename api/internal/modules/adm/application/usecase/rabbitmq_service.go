package usecase

import (
	"encoding/json"
	"log"

	"github.com/streadway/amqp"
)

// RabbitMQService maneja la comunicación con RabbitMQ
type RabbitMQService struct {
	Channel   *amqp.Channel
	QueueName string
}

// NewRabbitMQService crea una nueva instancia de RabbitMQService
func NewRabbitMQService(ch *amqp.Channel, queueName string) *RabbitMQService {
	return &RabbitMQService{Channel: ch, QueueName: queueName}
}

// PublishMessage publica un mensaje en la cola de RabbitMQ
func (s *RabbitMQService) PublishMessage(body interface{}) error {
	messageBody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	err = s.Channel.Publish(
		"",          // Exchange (vacío para usar la cola directamente)
		s.QueueName, // Routing Key (nombre de la cola)
		false,       // Mandatory
		false,       // Immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        messageBody,
		},
	)

	if err != nil {
		log.Printf("❌ Error publicando en RabbitMQ: %s", err)
		return err
	}

	log.Printf("✅ Mensaje publicado en RabbitMQ en la cola '%s'", s.QueueName)
	return nil
}
