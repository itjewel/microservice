package sender

import (
	"context"
	"log"

	"github.com/microservice-project/notification-service/internal/domain/entity"
)

type PushSender struct {
	fcmServerKey string
}

func NewPushSender(fcmServerKey string) *PushSender {
	return &PushSender{
		fcmServerKey: fcmServerKey,
	}
}

func (s *PushSender) Send(ctx context.Context, notification *entity.Notification) error {
	log.Printf("[PUSH SENDER] Sending push notification")
	log.Printf("  To:      user-%s", notification.UserID.String())
	log.Printf("  Title:   %s", notification.Title)
	log.Printf("  Body:    %s", notification.Body)
	log.Printf("  FCM Key: %s...", s.fcmServerKey[:min(10, len(s.fcmServerKey))])
	log.Printf("[PUSH SENDER] Push notification sent successfully (stub)")
	return nil
}
