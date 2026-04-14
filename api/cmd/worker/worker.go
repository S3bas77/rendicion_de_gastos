package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	rabbitmq "GoTest/internal/modules/adm/infrastructure/messaging"

	"github.com/streadway/amqp"
)

func main() {
	// Cargar configuración
	conf, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("❌ Error cargando configuración: %v", err)
	}

	// Canal de notificación para interrupciones del sistema
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	var rabbitConn *amqp.Connection
	var rabbitChannel *amqp.Channel

	// Intentar reconectar en caso de fallo
	for {
		rabbitConn, err = config.GetRabbitMQConnection(conf)
		if err == nil {
			break
		}

		log.Printf("⚠️ No se pudo conectar a RabbitMQ: %v. Reintentando en 5s...", err)
		time.Sleep(5 * time.Second)
	}
	defer rabbitConn.Close()

	// Crear un canal en RabbitMQ
	rabbitChannel, err = rabbitConn.Channel()
	if err != nil {
		log.Fatalf("❌ No se pudo abrir un canal en RabbitMQ: %v", err)
	}
	defer rabbitChannel.Close()

	// Asegurar que la cola existe antes de consumir mensajes
	if err := config.EnsureQueueExists(rabbitChannel, "email_queue"); err != nil {
		log.Fatalf("❌ No se pudo asegurar la cola email_queue: %v", err)
	}

	// Crear servicio de email
	emailService := usecase.NewSMTPEmailService(conf)

	// Iniciar el consumidor de RabbitMQ en una goroutine
	go rabbitmq.ConsumeEmails(rabbitChannel, "email_queue", emailService)

	// Mantener el worker corriendo hasta que reciba una señal de interrupción
	<-stopChan
	log.Println("🛑 Apagando worker limpiamente...")
}
