package entity

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/microservice-project/notification-service/internal/domain/valueobject"
)

type NotificationStatus string

const (
	StatusPending   NotificationStatus = "pending"
	StatusSent      NotificationStatus = "sent"
	StatusDelivered NotificationStatus = "delivered"
	StatusFailed    NotificationStatus = "failed"
	StatusRead      NotificationStatus = "read"
)

type Notification struct {
	ID         uuid.UUID              `gorm:"type:uuid;primaryKey"`
	UserID     uuid.UUID              `gorm:"type:uuid;not null;index"`
	TemplateID *uuid.UUID             `gorm:"type:uuid"`
	Channel    valueobject.Channel    `gorm:"type:varchar(10);not null"`
	Title      string                 `gorm:"type:varchar(255);not null"`
	Body       string                 `gorm:"type:text;not null"`
	Status     NotificationStatus     `gorm:"type:varchar(20);not null;default:'pending'"`
	Metadata   map[string]interface{} `gorm:"-"`
	MetadataDB string                 `gorm:"column:metadata;type:jsonb;default:'{}'"`
	SentAt     *time.Time             `gorm:"type:timestamptz"`
	ReadAt     *time.Time             `gorm:"type:timestamptz"`
	CreatedAt  time.Time              `gorm:"type:timestamptz;not null"`
	UpdatedAt  time.Time              `gorm:"type:timestamptz;not null"`
}

func (Notification) TableName() string {
	return "notifications"
}

func NewNotification(userID uuid.UUID, channel valueobject.Channel, title, body string, templateID *uuid.UUID, metadata map[string]interface{}) *Notification {
	now := time.Now()
	return &Notification{
		ID:         uuid.New(),
		UserID:     userID,
		TemplateID: templateID,
		Channel:    channel,
		Title:      title,
		Body:       body,
		Status:     StatusPending,
		Metadata:   metadata,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

func (n *Notification) MarkAsSent() {
	now := time.Now()
	n.Status = StatusSent
	n.SentAt = &now
	n.UpdatedAt = now
}

func (n *Notification) MarkAsFailed() {
	n.Status = StatusFailed
	n.UpdatedAt = time.Now()
}

func (n *Notification) MarkAsRead() {
	now := time.Now()
	n.Status = StatusRead
	n.ReadAt = &now
	n.UpdatedAt = now
}

func (n *Notification) SerializeMetadata() error {
	if n.Metadata == nil {
		n.MetadataDB = "{}"
		return nil
	}
	data, err := json.Marshal(n.Metadata)
	if err != nil {
		return err
	}
	n.MetadataDB = string(data)
	return nil
}

func (n *Notification) DeserializeMetadata() error {
	if n.MetadataDB == "" || n.MetadataDB == "{}" {
		n.Metadata = make(map[string]interface{})
		return nil
	}
	return json.Unmarshal([]byte(n.MetadataDB), &n.Metadata)
}
