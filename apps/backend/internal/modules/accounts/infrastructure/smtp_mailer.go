package infrastructure

import (
	"context"
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

const (
	smtpDialTimeout  = 5 * time.Second
	smtpTotalTimeout = 10 * time.Second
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

// Send delivers a plain-text UTF-8 email using net/smtp with dial/write timeouts and STARTTLS.
func (m SMTPMailer) Send(ctx context.Context, to, subject, body string) error {
	addr := net.JoinHostPort(m.config.Host, m.config.Port)
	if ctx == nil {
		ctx = context.Background()
	}
	sendCtx, cancel := context.WithTimeout(ctx, smtpTotalTimeout)
	defer cancel()

	dialer := &net.Dialer{Timeout: smtpDialTimeout}
	conn, err := dialer.DialContext(sendCtx, "tcp", addr)
	if err != nil {
		return err
	}
	if deadline, ok := sendCtx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, m.config.Host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		tlsCfg := &tls.Config{ServerName: m.config.Host, MinVersion: tls.VersionTLS12}
		if err := client.StartTLS(tlsCfg); err != nil {
			return err
		}
	}
	if m.config.Username != "" {
		auth := smtp.PlainAuth("", m.config.Username, m.config.Password, m.config.Host)
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	envelope := envelopeAddress(m.config.From)
	if err := client.Mail(envelope); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(buildMessage(m.config.From, to, subject, body)); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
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
