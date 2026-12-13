package infrastructure

import (
	"context"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
)

// SMTPConfig configures SMTPMailer.
type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

// SMTPMailer sends plain-text Spanish emails via net/smtp (STARTTLS when supported).
type SMTPMailer struct {
	config SMTPConfig
}

// NewSMTPMailer builds an SMTPMailer from cfg.
func NewSMTPMailer(cfg SMTPConfig) SMTPMailer {
	if cfg.Port == "" {
		cfg.Port = "587"
	}
	if cfg.From == "" {
		cfg.From = cfg.Username
	}
	return SMTPMailer{config: cfg}
}

// Send delivers a plain-text UTF-8 email using net/smtp.
func (m SMTPMailer) Send(_ context.Context, to, subject, body string) error {
	addr := net.JoinHostPort(m.config.Host, m.config.Port)
	var auth smtp.Auth
	if m.config.Username != "" {
		auth = smtp.PlainAuth("", m.config.Username, m.config.Password, m.config.Host)
	}
	envelope := envelopeAddress(m.config.From)
	msg := buildMessage(m.config.From, to, subject, body)
	return smtp.SendMail(addr, auth, envelope, []string{to}, msg)
}

func envelopeAddress(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if parsed, err := mail.ParseAddress(trimmed); err == nil && parsed.Address != "" {
		return parsed.Address
	}
	return trimmed
}

func sanitizeHeader(value string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(strings.TrimSpace(value))
}

func buildMessage(from, to, subject, body string) []byte {
	encodedSubject := mime.QEncoding.Encode("UTF-8", sanitizeHeader(subject))
	msg := strings.Join([]string{
		fmt.Sprintf("From: %s", sanitizeHeader(from)),
		fmt.Sprintf("To: %s", sanitizeHeader(to)),
		fmt.Sprintf("Subject: %s", encodedSubject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")
	return []byte(msg)
}
