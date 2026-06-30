package sender

import (
	"context"
	"log"

	"github.com/microservice-project/notification-service/internal/domain/entity"
)

type EmailSender struct {
	smtpHost string
	smtpPort string
	from     string
}

func NewEmailSender(smtpHost, smtpPort, from string) *EmailSender {
	return &EmailSender{
		smtpHost: smtpHost,
		smtpPort: smtpPort,
		from:     from,
	}
}

func (s *EmailSender) Send(ctx context.Context, notification *entity.Notification) error {
	log.Printf("[EMAIL SENDER] Sending email notification")
	log.Printf("  From:    %s", s.from)
	log.Printf("  To:      user-%s@example.com", notification.UserID.String())
	log.Printf("  Subject: %s", notification.Title)
	log.Printf("  Body:    %s", notification.Body)
	log.Printf("  SMTP:    %s:%s", s.smtpHost, s.smtpPort)
	log.Printf("[EMAIL SENDER] Email sent successfully (stub)")
	return nil
}
