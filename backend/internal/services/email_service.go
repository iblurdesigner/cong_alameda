package services

import (
	"fmt"
	"log"
	"net/mail"
	"net/smtp"
	"strings"
)

func hasCRLF(s string) bool {
	return strings.ContainsAny(s, "\r\n")
}

func validateEmailHeaderValue(name, value string) error {
	if hasCRLF(value) {
		return fmt.Errorf("invalid %s header value: contains newline", name)
	}
	return nil
}

func validateEmailAddress(value string) (string, error) {
	if hasCRLF(value) {
		return "", fmt.Errorf("invalid email address: contains newline")
	}
	parsed, err := mail.ParseAddress(strings.TrimSpace(value))
	if err != nil || parsed.Address == "" || hasCRLF(parsed.Address) {
		return "", fmt.Errorf("invalid email address")
	}
	return parsed.Address, nil
}

// EmailService defines the interface for sending emails
type EmailService interface {
	SendPasswordReset(email string, token string) error
}

// ConsoleEmailService logs recovery URLs to stdout. When includeToken is false
// (non-development environments) the recovery token is never logged.
type ConsoleEmailService struct {
	frontendURL  string
	includeToken bool
}

// NewConsoleEmailService creates a development ConsoleEmailService that logs
// the full recovery URL (kept for backwards compatibility in tests).
func NewConsoleEmailService(frontendURL string) *ConsoleEmailService {
	return &ConsoleEmailService{frontendURL: frontendURL, includeToken: true}
}

// NewConsoleEmailServiceForEnv creates a ConsoleEmailService that only logs
// the recovery token when env is development or test.
func NewConsoleEmailServiceForEnv(frontendURL, env string) *ConsoleEmailService {
	include := strings.EqualFold(env, "development") || strings.EqualFold(env, "test")
	return &ConsoleEmailService{frontendURL: frontendURL, includeToken: include}
}

// SendPasswordReset logs the recovery URL to stdout in development, or a
// token-free notice otherwise.
func (s *ConsoleEmailService) SendPasswordReset(email string, token string) error {
	if s.includeToken {
		log.Printf("[Password Recovery] Link for %s: %s/recovery?token=%s", email, s.frontendURL, token)
		return nil
	}
	log.Printf("[Password Recovery] Request for %s ignored: SMTP email delivery is disabled and no token is logged outside development", email)
	return nil
}

// SMTPEmailService sends password recovery emails through SMTP.
type SMTPEmailService struct {
	config      EmailConfig
	frontendURL string
	sendMail    func(addr string, a smtp.Auth, from string, to []string, msg []byte) error
}

// NewSMTPEmailService creates an SMTPEmailService backed by the configured SMTP server.
func NewSMTPEmailService(config EmailConfig, frontendURL string) *SMTPEmailService {
	return &SMTPEmailService{
		config:      config,
		frontendURL: frontendURL,
		sendMail:    smtp.SendMail,
	}
}

// SendPasswordReset sends the password recovery link to the user's email.
func (s *SMTPEmailService) SendPasswordReset(email string, token string) error {
	cleanTo, err := validateEmailAddress(email)
	if err != nil {
		return err
	}
	cleanFrom, err := validateEmailAddress(s.config.FromEmail)
	if err != nil {
		return err
	}
	fromName := s.config.FromName
	if fromName == "" {
		fromName = "Congregación Alameda"
	}
	if err := validateEmailHeaderValue("From", fromName); err != nil {
		return err
	}
	if err := validateEmailHeaderValue("reset token", token); err != nil {
		return err
	}
	resetLink := fmt.Sprintf("%s/recovery?token=%s", s.frontendURL, token)

	var msg strings.Builder
	fmt.Fprintf(&msg, "From: %s <%s>\r\n", fromName, cleanFrom)
	fmt.Fprintf(&msg, "To: %s\r\n", cleanTo)
	msg.WriteString("Subject: Recuperación de Contraseña - Congregación Alameda\r\n")
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	fmt.Fprintf(&msg, "Hola,\r\n\r\nRecibimos una solicitud para restablecer tu contraseña.\r\n\r\nHaz click en el siguiente enlace para crear una nueva contraseña:\r\n\r\n%s\r\n\r\nEste enlace es válido por 15 minutos. Si no solicitaste este cambio, puedes ignorar este email.\r\n\r\nSaludos,\r\nCongregación Alameda\r\n", resetLink)

	addr := fmt.Sprintf("%s:%s", s.config.SMTPHost, s.config.SMTPPort)
	var auth smtp.Auth
	if s.config.SMTPUsername != "" {
		auth = smtp.PlainAuth("", s.config.SMTPUsername, s.config.SMTPPassword, s.config.SMTPHost)
	}

	if err := s.sendMail(addr, auth, cleanFrom, []string{cleanTo}, []byte(msg.String())); err != nil {
		log.Printf("[Password Recovery] Failed to send email to %s: %v", cleanTo, err)
		return fmt.Errorf("failed to send password reset email: %w", err)
	}
	log.Printf("[Password Recovery] Email sent successfully to %s", cleanTo)
	return nil
}
