package services

import (
	"fmt"
	"net/smtp"
)

type EmailService struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func NewEmailService(host, port, username, password, from string) *EmailService {
	return &EmailService{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     from,
	}
}
func (s *EmailService) SendWelcomeEmail(toEmail, uName string) error {
	auth := smtp.PlainAuth("", s.Username, s.Password, s.Host)
	subject := "Subject: Welcome to TecjGist \n"
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	body := fmt.Sprintf(`
	<h1>Welcome Aboard ^s!</h1>
	<p>Thanks for signing up for TechGist Blog. We are thrilled to have you here.</p>
		<p>Start exploring or writing your first tech gist today!</p>
		<br>
		<p>Cheers,<br>The TechGist Team</p>
	`, uName)
	msg := []byte(subject + mime + body)
	addr := s.Host + ":" + s.Port
	err := smtp.SendMail(addr, auth, s.From, []string{toEmail}, msg)
	return err
}
