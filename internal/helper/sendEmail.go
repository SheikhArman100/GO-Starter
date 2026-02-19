package helper

import (
	"fmt"
	"my-project/internal/config"
	"net/smtp"
)

// SendEmail sends an email using SMTP with provided configuration
func SendEmail(cfg config.SMTPConfig, to, body, subject string) error {
	msg := []byte(fmt.Sprintf(
		"To: %s\r\nSubject: %s\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		to, subject, body,
	))

	auth := smtp.PlainAuth("", cfg.From, cfg.Password, cfg.Host)
	return smtp.SendMail(fmt.Sprintf("%s:%d", cfg.Host, cfg.Port), auth, cfg.From, []string{to}, msg)
}
