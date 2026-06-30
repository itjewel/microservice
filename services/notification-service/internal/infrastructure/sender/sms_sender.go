package sender

import (
	"context"
	"log"

	"github.com/microservice-project/notification-service/internal/domain/entity"
)

type SMSSender struct {
	apiKey    string
	apiSecret string
	fromPhone string
}

func NewSMSSender(apiKey, apiSecret, fromPhone string) *SMSSender {
	return &SMSSender{
		apiKey:    apiKey,
		apiSecret: apiSecret,
		fromPhone: fromPhone,
	}
}

func (s *SMSSender) Send(ctx context.Context, notification *entity.Notification) error {
	log.Printf("[SMS SENDER] Sending SMS notification")
	log.Printf("  From:    %s", s.fromPhone)
	log.Printf("  To:      user-%s", notification.UserID.String())
	log.Printf("  Message: %s", notification.Body)
	log.Printf("[SMS SENDER] SMS sent successfully (stub)")
	return nil
}
