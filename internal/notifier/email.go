package notifier

import (
	"context"
	"fmt"
	"net/smtp"
)

type EmailNotifier struct {
	host     string
	port     string
	username string
	password string
	from     string
	to       string
}

func NewEmailNotifier(
	host string,
	port string,
	username string,
	password string,
	from string,
	to string,
) *EmailNotifier {

	return &EmailNotifier{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
		to:       to,
	}
}

func (e *EmailNotifier) Send(
	ctx context.Context,
	notification Notification,
) error {

	auth := smtp.PlainAuth(
		"",
		e.username,
		e.password,
		e.host,
	)

	subject := fmt.Sprintf(
		"OpsGuardian Incident: %s",
		notification.Title,
	)

	body := RenderNotification(
		notification,
	)

	message := []byte(
		"Subject: " + subject + "\r\n" +
			"\r\n" +
			body,
	)

	return smtp.SendMail(
		e.host+":"+e.port,
		auth,
		e.from,
		[]string{e.to},
		message,
	)
}