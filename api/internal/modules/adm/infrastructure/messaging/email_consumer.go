package rabbitmq

import (
	"encoding/json"
	"log"

	"GoTest/internal/modules/adm/application/usecase"

	"github.com/streadway/amqp"
)

// CorreoSend representa la estructura del mensaje en la cola (mapeo del JSON entrante)
type CorreoSend struct {
	To      string `json:"correoElectronico"`
	Phone   string `json:"telefono"`
	Subject string `json:"asunto"`
	Body    string `json:"cuerpo"`
}

// ConsumeEmails escucha la cola y procesa los mensajes de correo
func ConsumeEmails(ch *amqp.Channel, queueName string, emailService usecase.EmailService) {
	msgs, err := ch.Consume(
		queueName, // Nombre de la cola
		"",        // Nombre del consumidor (auto-generado si está vacío)
		true,      // Auto-Acknowledge
		false,     // Exclusivo
		false,     // No-local
		false,     // No-wait
		nil,       // Argumentos adicionales
	)
	if err != nil {
		log.Fatalf("❌ Error al consumir mensajes de RabbitMQ: %v", err)
	}

	log.Println("📩 Esperando mensajes de correo...")

	for msg := range msgs {
		var correoSend CorreoSend
		log.Printf("📨 Mensaje recibido: %s", msg.Body)

		// Decodificar mensaje JSON
		if err := json.Unmarshal(msg.Body, &correoSend); err != nil {
			log.Printf("⚠️ Error al decodificar mensaje: %v", err)
			continue
		}

		// Verificar si el campo "To" está vacío
		if correoSend.To == "" {
			log.Println("⚠️ Correo recibido sin destinatario. Descartando.")
			continue
		}

		// Convertir `CorreoSend` a `EmailRequest`
		emailRequest := usecase.EmailRequest{
			To:      correoSend.To,
			Subject: correoSend.Subject,
			Body:    correoSend.Body,
		}

		// Simular un retraso de 1 minuto antes de enviar el correo impor "time"
		//log.Println("⏳ Simulando retraso de 1 minuto antes de enviar el correo...")
		//time.Sleep(1 * time.Minute)

		// Enviar el correo con la estructura correcta
		err := emailService.SendEmail(emailRequest)
		if err != nil {
			log.Printf("❌ Error enviando correo: %v", err)
		} else {
			log.Printf("✅ Correo enviado a %s", correoSend.To)
		}
	}
}
