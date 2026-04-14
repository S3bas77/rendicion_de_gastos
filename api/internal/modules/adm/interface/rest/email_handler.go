package rest

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	rabbitmq "GoTest/internal/modules/adm/infrastructure/messaging"
	"GoTest/internal/utils"

	"github.com/streadway/amqp"
)

// EmailHandler maneja las solicitudes HTTP de envío de correos
type EmailHandler struct {
	RabbitMQChannel *amqp.Channel
	QueueName       string
}

// NewEmailHandler crea un nuevo EmailHandler
func NewEmailHandler(ch *amqp.Channel, queueName string) *EmailHandler {
	return &EmailHandler{
		RabbitMQChannel: ch,
		QueueName:       queueName,
	}
}

// SendEmailHandler godoc
// @Summary     Enviar un correo electrónico
// @Description Recibe la solicitud de envío y la encola en RabbitMQ para ser procesada de forma asíncrona
// @Tags        Email
// @Accept      json
// @Produce     json
// @Param       request  body      rabbitmq.CorreoSend  true  "Datos del correo a enviar"
// @Success     202  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/send-email [post]
func (h *EmailHandler) SendEmailHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now() // Inicia medición de tiempo

	var email rabbitmq.CorreoSend

	// Decodificar JSON
	if err := json.NewDecoder(r.Body).Decode(&email); err != nil {
		log.Println("❌ Error en JSON:", err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}

	// Publicar mensaje en RabbitMQ
	err := rabbitmq.PublishEmailMessage(h.RabbitMQChannel, h.QueueName, email)
	if err != nil {
		log.Println("❌ Error publicando en RabbitMQ:", err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error al publicar mensaje en la cola", nil)), http.StatusInternalServerError)
		return
	}

	elapsed := time.Since(start) // Calcula el tiempo transcurrido
	log.Printf("✅ Correo encolado en RabbitMQ en %s", elapsed)

	// Responder inmediatamente
	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusAccepted, true, "Correo en proceso de envío", nil))
}
