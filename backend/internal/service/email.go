package service

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"net/smtp"
	"strconv"
)

// EmailSender sends email notifications
type EmailSender struct {
	host     string
	port     int
	username string
	password string
	from     string
	enabled  bool
}

// NewEmailSender creates a new EmailSender
func NewEmailSender(host string, port int, username, password, from string, enabled bool) *EmailSender {
	return &EmailSender{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
		enabled:  enabled,
	}
}

// emailTemplate is a simple HTML email template
const emailTemplate = `<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>{{.Subject}}</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    {{.Body}}
</body>
</html>`

// Send sends an email notification
func (s *EmailSender) Send(ctx context.Context, to string, subject string, htmlBody string) error {
	if !s.enabled {
		return nil
	}

	// Parse the template
	tmpl, err := template.New("email").Parse(emailTemplate)
	if err != nil {
		return fmt.Errorf("parse email template: %w", err)
	}

	// Execute the template
	var body bytes.Buffer
	err = tmpl.Execute(&body, map[string]string{
		"Subject": subject,
		"Body":    htmlBody,
	})
	if err != nil {
		return fmt.Errorf("execute email template: %w", err)
	}

	// Construct the email message
	message := fmt.Sprintf("From: %s\r\n", s.from)
	message += fmt.Sprintf("To: %s\r\n", to)
	message += fmt.Sprintf("Subject: %s\r\n", subject)
	message += "MIME-Version: 1.0\r\n"
	message += "Content-Type: text/html; charset=UTF-8\r\n"
	message += "\r\n"
	message += body.String()

	// Set up authentication
	auth := smtp.PlainAuth("", s.username, s.password, s.host)

	// Send the email
	addr := s.host + ":" + strconv.Itoa(s.port)
	err = smtp.SendMail(addr, auth, s.from, []string{to}, []byte(message))
	if err != nil {
		return fmt.Errorf("send email: %w", err)
	}

	return nil
}
