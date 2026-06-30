package dto

import (
	"time"

	"github.com/microservice-project/notification-service/internal/domain/entity"
)

type NotificationResponse struct {
	ID         string                 `json:"id"`
	UserID     string                 `json:"user_id"`
	TemplateID string                 `json:"template_id,omitempty"`
	Channel    string                 `json:"channel"`
	Title      string                 `json:"title"`
	Body       string                 `json:"body"`
	Status     string                 `json:"status"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	SentAt     *time.Time             `json:"sent_at,omitempty"`
	ReadAt     *time.Time             `json:"read_at,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
}

type TemplateResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Channel   string    `json:"channel"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PaginatedNotificationResponse struct {
	Notifications []NotificationResponse `json:"notifications"`
	Total         int64                  `json:"total"`
	Page          int                    `json:"page"`
	PageSize      int                    `json:"page_size"`
}

type PaginatedTemplateResponse struct {
	Templates []TemplateResponse `json:"templates"`
	Total     int64              `json:"total"`
	Page      int                `json:"page"`
	PageSize  int                `json:"page_size"`
}

func ToNotificationResponse(n *entity.Notification) NotificationResponse {
	resp := NotificationResponse{
		ID:       n.ID.String(),
		UserID:   n.UserID.String(),
		Channel:  string(n.Channel),
		Title:    n.Title,
		Body:     n.Body,
		Status:   string(n.Status),
		Metadata: n.Metadata,
		SentAt:   n.SentAt,
		ReadAt:   n.ReadAt,
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
	}
	if n.TemplateID != nil {
		resp.TemplateID = n.TemplateID.String()
	}
	return resp
}

func ToTemplateResponse(t *entity.Template) TemplateResponse {
	return TemplateResponse{
		ID:        t.ID.String(),
		Name:      t.Name,
		Channel:   string(t.Channel),
		Subject:   t.Subject,
		Body:      t.Body,
		IsActive:  t.IsActive,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}
