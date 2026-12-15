package notify

import (
	"crypto/tls"
	"fmt"
	"mime"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"mysso/backend/internal/config"
)

type Mailer interface {
	Send(to, subject, body string) error
	Enabled() bool
}

type SMTPMailer struct {
	host     string
	port     string
	username string
	password string
	from     string
	forceSSL bool
	timeout  time.Duration
}

type DisabledMailer struct{}

func NewMailer(cfg config.SMTPConfig) Mailer {
	if cfg.Host == "" || cfg.Port == "" || cfg.From == "" {
		return DisabledMailer{}
	}
	return SMTPMailer{
		host:     cfg.Host,
		port:     cfg.Port,
		username: cfg.Username,
		password: cfg.Password,
		from:     cfg.From,
		forceSSL: cfg.ForceSSL,
		timeout:  10 * time.Second,
	}
}

func (m SMTPMailer) Enabled() bool { return true }

func (m SMTPMailer) Send(to, subject, body string) error {
	fromAddress, err := mail.ParseAddress(m.from)
	if err != nil {
		return fmt.Errorf("invalid smtp from address: %w", err)
	}
	toAddress, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("invalid recipient address: %w", err)
	}

	conn, err := dialSafeSMTP(m.host, m.port, m.timeout)
	if err != nil {
		return err
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(m.timeout))

	clientConn := conn
	if m.forceSSL {
		tlsConn := tls.Client(conn, &tls.Config{MinVersion: tls.VersionTLS12, ServerName: m.host})
		if err := tlsConn.Handshake(); err != nil {
			return sanitizeSMTPError("tls", err)
		}
		clientConn = tlsConn
	}

	client, err := smtp.NewClient(clientConn, m.host)
	if err != nil {
		return sanitizeSMTPError("greeting", err)
	}
	defer client.Close()

	if !m.forceSSL {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{MinVersion: tls.VersionTLS12, ServerName: m.host}); err != nil {
				return sanitizeSMTPError("starttls", err)
			}
		}
	}

	if m.username != "" {
		auth := smtp.PlainAuth("", m.username, m.password, m.host)
		if err := client.Auth(auth); err != nil {
			return sanitizeSMTPError("auth", err)
		}
	}

	cleanSubject := strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == 0 {
			return ' '
		}
		return r
	}, strings.TrimSpace(subject))
	encodedSubject := mime.QEncoding.Encode("utf-8", cleanSubject)

	message := []byte("From: " + fromAddress.String() + "\r\n" +
		"To: " + toAddress.String() + "\r\n" +
		"Subject: " + encodedSubject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		body + "\r\n")
	if err := client.Mail(fromAddress.Address); err != nil {
		return sanitizeSMTPError("mail", err)
	}
	if err := client.Rcpt(toAddress.Address); err != nil {
		return sanitizeSMTPError("recipient", err)
	}
	writer, err := client.Data()
	if err != nil {
		return sanitizeSMTPError("data", err)
	}
	if _, err := writer.Write(message); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func (DisabledMailer) Send(_, _, _ string) error { return fmt.Errorf("smtp not configured") }

func (DisabledMailer) Enabled() bool { return false }
