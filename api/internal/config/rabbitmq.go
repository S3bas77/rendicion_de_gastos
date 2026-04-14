package config

import (
	"fmt"
	"log"
	"time"

	"github.com/streadway/amqp"
)

// GetRabbitMQConnection establece y devuelve una conexión con RabbitMQ
func GetRabbitMQConnection(conf *Config) (*amqp.Connection, error) {
	// Construir la URL de conexión
	rabbitMQURL := fmt.Sprintf("amqp://%s:%s@%s:%d/",
		conf.RabbitMQUser, conf.RabbitMQPassword, conf.RabbitMQHost, conf.RabbitMQPort)

	var conn *amqp.Connection
	var err error

	// Intentar conectar con reintentos
	for i := 0; i < 5; i++ {
		conn, err = amqp.Dial(rabbitMQURL)
		if err == nil {
			log.Println("🐰 Conexión establecida con RabbitMQ")
			return conn, nil
		}

		log.Printf("❌ Error conectando a RabbitMQ: %s. Reintentando...", err)
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("fallo al conectar con RabbitMQ después de múltiples intentos: %w", err)
}

// EnsureQueueExists declara la cola en RabbitMQ si no existe
func EnsureQueueExists(ch *amqp.Channel, queueName string) error {
	_, err := ch.QueueDeclare(
		queueName, // Nombre de la cola
		true,      // Durable (persiste después de reinicios)
		false,     // No auto-eliminar
		false,     // No exclusiva
		false,     // No espera
		nil,       // No argumentos adicionales
	)
	if err != nil {
		log.Printf("❌ Error declarando la cola %s: %v", queueName, err)
		return err
	}

	log.Printf("✅ Cola '%s' asegurada en RabbitMQ", queueName)
	return nil
}
