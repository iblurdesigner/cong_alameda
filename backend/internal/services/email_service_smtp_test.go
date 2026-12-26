package services

import (
	"bytes"
	"errors"
	"log"
	"net/smtp"
	"strings"
	"testing"
)

func TestConsoleEmailService_ProductionDoesNotLogToken(t *testing.T) {
	var buf bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(originalOutput)

	svc := NewConsoleEmailServiceForEnv("https://app.example.com", "production")
	if err := svc.SendPasswordReset("user@example.com", "secret-token-xyz"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if strings.Contains(output, "secret-token-xyz") {
		t.Fatalf("production console logger must not log reset token: %s", output)
	}
}

func TestSMTPEmailService_SendPasswordResetSendsLink(t *testing.T) {
	cfg := EmailConfig{
		SMTPHost:     "smtp.example.com",
		SMTPPort:     "587",
		SMTPUsername: "smtp-user",
		SMTPPassword: "smtp-pass",
		FromEmail:    "noreply@example.com",
		FromName:     "Congregación Alameda",
		Enabled:      true,
	}
	svc := NewSMTPEmailService(cfg, "https://app.example.com")

	var gotAddr, gotFrom string
	var gotTo []string
	var gotMsg string
	svc.sendMail = func(addr string, _ smtp.Auth, from string, to []string, msg []byte) error {
		gotAddr = addr
		gotFrom = from
		gotTo = to
		gotMsg = string(msg)
		return nil
	}

	if err := svc.SendPasswordReset("user@example.com", "reset-token-123"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotAddr != "smtp.example.com:587" {
		t.Fatalf("unexpected smtp addr: %q", gotAddr)
	}
	if gotFrom != "noreply@example.com" {
		t.Fatalf("unexpected from: %q", gotFrom)
	}
	if len(gotTo) != 1 || gotTo[0] != "user@example.com" {
		t.Fatalf("unexpected recipients: %v", gotTo)
	}
	if !strings.Contains(gotMsg, "https://app.example.com/recovery?token=reset-token-123") {
		t.Fatalf("message should contain reset link, got: %s", gotMsg)
	}
	if !strings.Contains(gotMsg, "Subject: ") {
		t.Fatalf("message should contain Subject header, got: %s", gotMsg)
	}
}

func TestSMTPEmailService_ReturnsErrorWhenSendFails(t *testing.T) {
	svc := NewSMTPEmailService(EmailConfig{FromEmail: "noreply@example.com"}, "https://app.example.com")
	svc.sendMail = func(string, smtp.Auth, string, []string, []byte) error {
		return errors.New("smtp down")
	}

	if err := svc.SendPasswordReset("user@example.com", "tok"); err == nil {
		t.Fatal("expected error when SMTP send fails")
	}
}

func TestSMTPEmailService_RejectsHeaderInjection(t *testing.T) {
	cases := []struct {
		name     string
		fromName string
		fromMail string
		to       string
	}{
		{name: "crlf in recipient", fromName: "App", fromMail: "noreply@example.com", to: "user@example.com\r\nBcc: evil@example.com"},
		{name: "lf in recipient", fromName: "App", fromMail: "noreply@example.com", to: "user@example.com\nBcc: evil@example.com"},
		{name: "invalid recipient email", fromName: "App", fromMail: "noreply@example.com", to: "not-an-email"},
		{name: "crlf in from name", fromName: "App\r\nBcc: evil@example.com", fromMail: "noreply@example.com", to: "user@example.com"},
		{name: "crlf in from email", fromName: "App", fromMail: "noreply@example.com\r\nX-Evil: 1", to: "user@example.com"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			svc := NewSMTPEmailService(EmailConfig{
				FromEmail: tc.fromMail,
				FromName:  tc.fromName,
			}, "https://app.example.com")
			svc.sendMail = func(string, smtp.Auth, string, []string, []byte) error {
				called = true
				return nil
			}
			if err := svc.SendPasswordReset(tc.to, "tok"); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if called {
				t.Fatalf("sendMail must not be called for %s", tc.name)
			}
		})
	}
}
