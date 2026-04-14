package usecase

import (
	"fmt"
	"log"

	"GoTest/internal/config"

	"github.com/go-playground/validator/v10"
	"gopkg.in/gomail.v2"
)

// EmailService define la interfaz para el envío de correos
type EmailService interface {
	SendEmail(email EmailRequest) error
}

// SMTPEmailService implementa EmailService con SMTP
type SMTPEmailService struct {
	Config    *config.Config
	Validator *validator.Validate
}

// NewSMTPEmailService retorna una nueva instancia del servicio de email con validación
func NewSMTPEmailService(cfg *config.Config) *SMTPEmailService {
	return &SMTPEmailService{
		Config:    cfg,
		Validator: validator.New(), // Inicializa el validador
	}
}

// EmailRequest estructura para la validación del email
type EmailRequest struct {
	To      string `json:"correoElectronico" validate:"required,email"`
	Subject string `json:"asunto" validate:"required,min=3,max=100"`
	Body    string `json:"cuerpo" validate:"required"`
}

// SendEmail valida y envía un correo electrónico usando SMTP
func (s *SMTPEmailService) SendEmail(email EmailRequest) error {
	// Validar la estructura antes de enviarla
	err := s.Validator.Struct(email)
	if err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			log.Printf("❌ Error de validación en %s: %s", err.Field(), err.Tag())
		}
		return fmt.Errorf("❌ Error en la validación del email: %v", err)
	}

	smtpHost := s.Config.EmailHost
	smtpPort := s.Config.EmailPort
	smtpUser := s.Config.EmailUser
	smtpPass := s.Config.EmailPassword
	emailFrom := s.Config.EmailFrom

	if smtpHost == "" || smtpUser == "" || smtpPass == "" || emailFrom == "" || smtpPort == 0 {
		log.Println("❌ ERROR: Faltan variables de entorno para SMTP")
		return fmt.Errorf("faltan variables de entorno para el envío de correos")
	}

	log.Printf("📧 Enviando correo desde: %s", emailFrom)

	mail := gomail.NewMessage()
	mail.SetHeader("From", emailFrom)
	mail.SetHeader("To", email.To)
	mail.SetHeader("Subject", email.Subject)
	mail.SetBody("text/html", email.Body)

	dialer := gomail.NewDialer(smtpHost, smtpPort, smtpUser, smtpPass)
	err = dialer.DialAndSend(mail)
	if err != nil {
		log.Printf("❌ Error enviando correo a %s: %s", email.To, err)
		return err
	}

	log.Printf("✅ Correo enviado con éxito a %s", email.To)
	return nil
}
