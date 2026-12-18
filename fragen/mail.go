package fragen

import (
	"fmt"
	"net/smtp"
	"strings"
)

type MailConfig struct {
	Addr     string
	Host     string
	Username string
	Password string
	From     string
}

type Format string

const (
	TextFormat Format = "text"
	HTMLFormat Format = "html"
)

func (c MailConfig) SendText(subject string, student Student, body string) error {
	return c.send(subject, student, body, "", TextFormat)
}

func (c MailConfig) SendHTML(subject string, student Student, body string) error {
	return c.send(subject, student, body, "", HTMLFormat)
}

func (c MailConfig) send(subject string, student Student, textBody, htmlBody string, format Format) error {
	if c.Addr == "" || c.Host == "" || c.From == "" {
		return fmt.Errorf("Mail-Konfiguration unvollständig")
	}
	to := student.EMailAdresse()
	headers := []string{
		fmt.Sprintf("From: %s", c.From),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
	}
	var content string
	if format == HTMLFormat {
		headers = append(headers, "Content-Type: text/html; charset=UTF-8")
		content = textBody
	} else {
		headers = append(headers, "Content-Type: text/plain; charset=UTF-8")
		content = textBody
	}
	message := strings.Join(headers, "\r\n") + "\r\n\r\n" + content
	var auth smtp.Auth
	if c.Username != "" {
		auth = smtp.PlainAuth("", c.Username, c.Password, c.Host)
	}
	return smtp.SendMail(c.Addr, auth, c.From, []string{to}, []byte(message))
}
