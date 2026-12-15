package notify

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"html"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"net/smtp"
	"regexp"
	"strings"
	"time"
	"unicode"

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

var safeHTTPURLPattern = regexp.MustCompile(`https?://[^\s<>"'` + "`" + `]+`)

func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func linkifyEscapedLine(line string) string {
	var b strings.Builder
	last := 0
	for _, loc := range safeHTTPURLPattern.FindAllStringIndex(line, -1) {
		start, end := loc[0], loc[1]
		if start > last {
			b.WriteString(html.EscapeString(line[last:start]))
		}
		rawURL := line[start:end]
		trimmedURL := strings.TrimRight(rawURL, ".,;:!?)]}>。")
		trailing := rawURL[len(trimmedURL):]
		escapedURL := html.EscapeString(trimmedURL)
		b.WriteString(`<a href="`)
		b.WriteString(escapedURL)
		b.WriteString(`" target="_blank" rel="noopener noreferrer" style="color:#1677ff;text-decoration:underline;word-break:break-all;">`)
		b.WriteString(escapedURL)
		b.WriteString(`</a>`)
		if trailing != "" {
			b.WriteString(html.EscapeString(trailing))
		}
		last = end
	}
	if last < len(line) {
		b.WriteString(html.EscapeString(line[last:]))
	}
	return b.String()
}

func renderSafeEmailHTML(subject, body string) string {
	isZH := containsCJK(subject) || containsCJK(body)
	buttonLabel := "Approve Sign-In"
	if isZH {
		buttonLabel = "前往批准登录"
	}

	normalized := strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var content strings.Builder
	for _, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			content.WriteString(`<div style="height:10px;"></div>`)
			continue
		}
		// Standalone magic link URL line -> render a single centered clickable primary CTA button.
		if safeHTTPURLPattern.MatchString(trimmed) && safeHTTPURLPattern.FindString(trimmed) == trimmed {
			escapedURL := html.EscapeString(trimmed)
			if strings.Contains(trimmed, "/login/magic?") {
				content.WriteString(`<div style="margin:24px 0;text-align:center;">`)
				content.WriteString(`<a href="` + escapedURL + `" target="_blank" rel="noopener noreferrer" style="display:inline-block;padding:12px 32px;background-color:#1677ff;color:#ffffff;font-size:15px;font-weight:600;text-decoration:none;border-radius:10px;">`)
				content.WriteString(html.EscapeString(buttonLabel))
				content.WriteString(`</a></div>`)
				continue
			}
			content.WriteString(`<p style="margin:6px 0 14px;font-size:13px;line-height:1.6;color:#475569;word-break:break-all;">`)
			content.WriteString(`<a href="` + escapedURL + `" target="_blank" rel="noopener noreferrer" style="color:#1677ff;text-decoration:underline;">` + escapedURL + `</a>`)
			content.WriteString(`</p>`)
			continue
		}
		content.WriteString(`<p style="margin:0 0 8px;font-size:14px;line-height:1.75;color:#1f2937;word-break:break-word;">`)
		content.WriteString(linkifyEscapedLine(rawLine))
		content.WriteString(`</p>`)
	}

	return `<!doctype html>
<html>
<head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1.0"></head>
<body style="margin:0;padding:24px 12px;background-color:#f4f7fb;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,'PingFang SC','Microsoft YaHei',sans-serif;">
  <table role="presentation" cellpadding="0" cellspacing="0" width="100%" style="max-width:560px;margin:0 auto;background-color:#ffffff;border-radius:16px;border:1px solid #e2e8f0;box-shadow:0 8px 24px rgba(15,23,42,0.06);">
    <tr>
      <td style="padding:28px 28px 24px;">
        <h2 style="margin:0 0 18px;font-size:18px;line-height:1.4;color:#0f172a;font-weight:600;">` + html.EscapeString(strings.TrimSpace(subject)) + `</h2>
        ` + content.String() + `
      </td>
    </tr>
  </table>
</body>
</html>`
}

func encodeQuotedPrintable(content string) (string, error) {
	var buf bytes.Buffer
	w := quotedprintable.NewWriter(&buf)
	if _, err := w.Write([]byte(content)); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func buildMultipartEmailMessage(fromHeader, toHeader, subject, body string) ([]byte, error) {
	cleanSubject := strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == 0 {
			return ' '
		}
		return r
	}, strings.TrimSpace(subject))
	encodedSubject := mime.QEncoding.Encode("utf-8", cleanSubject)

	var boundaryBytes [16]byte
	if _, err := rand.Read(boundaryBytes[:]); err != nil {
		return nil, err
	}
	boundary := "mysso-alt-" + hex.EncodeToString(boundaryBytes[:])

	plainBody := strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	plainQP, err := encodeQuotedPrintable(plainBody)
	if err != nil {
		return nil, err
	}
	htmlBody := renderSafeEmailHTML(cleanSubject, plainBody)
	htmlQP, err := encodeQuotedPrintable(htmlBody)
	if err != nil {
		return nil, err
	}

	var msg strings.Builder
	msg.WriteString("From: " + fromHeader + "\r\n")
	msg.WriteString("To: " + toHeader + "\r\n")
	msg.WriteString("Subject: " + encodedSubject + "\r\n")
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n")
	msg.WriteString("--" + boundary + "\r\n")
	msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	msg.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	msg.WriteString(plainQP)
	msg.WriteString("\r\n--" + boundary + "\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	msg.WriteString(htmlQP)
	msg.WriteString("\r\n--" + boundary + "--\r\n")
	return []byte(msg.String()), nil
}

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

	message, err := buildMultipartEmailMessage(fromAddress.String(), toAddress.String(), subject, body)
	if err != nil {
		return err
	}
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
