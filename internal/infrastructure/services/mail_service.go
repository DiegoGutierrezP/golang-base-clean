package services

import (
	"bytes"
	"fmt"
	"msa-auth-mfa/internal/config"
	"msa-auth-mfa/internal/infrastructure/templates"
	"text/template"
	"time"

	"gopkg.in/gomail.v2"
)

type MailService struct {
	host     string
	port     int
	username string
	password string
	from     string
}

// NewMailService crea una nueva instancia del servicio de correo.
func NewMailService(cfg *config.Config) *MailService {
	return &MailService{
		host:     cfg.Mail.Host,
		port:     cfg.Mail.Port,
		username: cfg.Mail.Username,
		password: cfg.Mail.Password,
		from:     cfg.Mail.FromAddress,
	}
}

func (m *MailService) SendMail(to []string, subject, htmlTemplate string, variables map[string]string, from string) error {
	htmlContent, err := m.renderTemplate(htmlTemplate, variables)
	if err != nil {
		return fmt.Errorf("error renderizando plantilla: %w", err)
	}

	sender := from
	if sender == "" {
		sender = m.from
	}

	// Crear mensaje
	msg := gomail.NewMessage()
	msg.SetHeader("From", sender)
	msg.SetHeader("To", to...)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", htmlContent)

	// Configurar conexión SMTP
	dialer := gomail.NewDialer(m.host, m.port, m.username, m.password)

	// Enviar correo
	if err := dialer.DialAndSend(msg); err != nil {
		return fmt.Errorf("error enviando correo: %w", err)
	}

	fmt.Printf("[%s] Correo enviado a %v\n", time.Now().Format(time.RFC3339), to)
	return nil
}

// renderTemplate carga la plantilla HTML y reemplaza variables.
func (m *MailService) renderTemplate(templateFile string, variables map[string]string) (string, error) {
	// templatePath := filepath.Join("internal", "infrastructure", "templates", templateFile)

	// tmpl, err := template.ParseFS(TemplatesFS, "templates/"+templateFile)
	tmpl, err := template.ParseFS(templates.TemplatesFS, "mail/"+templateFile)
	if err != nil {
		return "", fmt.Errorf("no se pudo leer la plantilla: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, variables); err != nil {
		return "", fmt.Errorf("error procesando la plantilla: %w", err)
	}

	return buf.String(), nil

}
