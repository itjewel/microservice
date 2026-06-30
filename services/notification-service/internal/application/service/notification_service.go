package service

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/microservice-project/notification-service/internal/application/dto"
	"github.com/microservice-project/notification-service/internal/domain/entity"
	"github.com/microservice-project/notification-service/internal/domain/repository"
	"github.com/microservice-project/notification-service/internal/domain/valueobject"
)

type NotificationService struct {
	notificationRepo repository.NotificationRepository
	templateRepo     repository.TemplateRepository
	senders          map[valueobject.Channel]repository.NotificationSender
}

func NewNotificationService(
	notificationRepo repository.NotificationRepository,
	templateRepo repository.TemplateRepository,
	senders map[valueobject.Channel]repository.NotificationSender,
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		templateRepo:     templateRepo,
		senders:          senders,
	}
}

func (s *NotificationService) SendNotification(ctx context.Context, req dto.SendNotificationRequest) (*dto.NotificationResponse, error) {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id: %w", err)
	}

	channel, err := valueobject.NewChannel(req.Channel)
	if err != nil {
		return nil, err
	}

	title := req.Title
	body := req.Body
	var templateID *uuid.UUID

	if req.TemplateID != "" {
		tmplID, err := uuid.Parse(req.TemplateID)
		if err != nil {
			return nil, fmt.Errorf("invalid template_id: %w", err)
		}
		templateID = &tmplID

		tmpl, err := s.templateRepo.FindByID(ctx, tmplID)
		if err != nil {
			return nil, fmt.Errorf("template not found: %w", err)
		}
		if !tmpl.IsActive {
			return nil, fmt.Errorf("template %s is not active", tmpl.Name)
		}

		renderedSubject, renderedBody, err := tmpl.Render(req.Metadata)
		if err != nil {
			return nil, fmt.Errorf("failed to render template: %w", err)
		}
		title = renderedSubject
		body = renderedBody
	}

	notification := entity.NewNotification(userID, channel, title, body, templateID, req.Metadata)
	if err := notification.SerializeMetadata(); err != nil {
		return nil, fmt.Errorf("failed to serialize metadata: %w", err)
	}

	if err := s.notificationRepo.Create(ctx, notification); err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	sender, ok := s.senders[channel]
	if !ok {
		notification.MarkAsFailed()
		s.notificationRepo.Update(ctx, notification)
		return nil, fmt.Errorf("no sender configured for channel: %s", channel)
	}

	if err := sender.Send(ctx, notification); err != nil {
		log.Printf("Failed to send notification %s: %v", notification.ID, err)
		notification.MarkAsFailed()
		s.notificationRepo.Update(ctx, notification)
		return nil, fmt.Errorf("failed to send notification: %w", err)
	}

	notification.MarkAsSent()
	if err := s.notificationRepo.Update(ctx, notification); err != nil {
		return nil, fmt.Errorf("failed to update notification status: %w", err)
	}

	if err := notification.DeserializeMetadata(); err != nil {
		log.Printf("Warning: failed to deserialize metadata: %v", err)
	}

	resp := dto.ToNotificationResponse(notification)
	return &resp, nil
}

func (s *NotificationService) GetNotification(ctx context.Context, id string) (*dto.NotificationResponse, error) {
	notificationID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid notification id: %w", err)
	}

	notification, err := s.notificationRepo.FindByID(ctx, notificationID)
	if err != nil {
		return nil, fmt.Errorf("notification not found: %w", err)
	}

	if err := notification.DeserializeMetadata(); err != nil {
		log.Printf("Warning: failed to deserialize metadata: %v", err)
	}

	resp := dto.ToNotificationResponse(notification)
	return &resp, nil
}

func (s *NotificationService) GetUserNotifications(ctx context.Context, userID string, page, pageSize int) (*dto.PaginatedNotificationResponse, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id: %w", err)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	notifications, total, err := s.notificationRepo.FindByUserID(ctx, uid, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch notifications: %w", err)
	}

	var items []dto.NotificationResponse
	for _, n := range notifications {
		if err := n.DeserializeMetadata(); err != nil {
			log.Printf("Warning: failed to deserialize metadata for %s: %v", n.ID, err)
		}
		items = append(items, dto.ToNotificationResponse(n))
	}

	return &dto.PaginatedNotificationResponse{
		Notifications: items,
		Total:         total,
		Page:          page,
		PageSize:      pageSize,
	}, nil
}

func (s *NotificationService) MarkAsRead(ctx context.Context, id string) (*dto.NotificationResponse, error) {
	notificationID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid notification id: %w", err)
	}

	notification, err := s.notificationRepo.FindByID(ctx, notificationID)
	if err != nil {
		return nil, fmt.Errorf("notification not found: %w", err)
	}

	notification.MarkAsRead()
	if err := s.notificationRepo.Update(ctx, notification); err != nil {
		return nil, fmt.Errorf("failed to update notification: %w", err)
	}

	if err := notification.DeserializeMetadata(); err != nil {
		log.Printf("Warning: failed to deserialize metadata: %v", err)
	}

	resp := dto.ToNotificationResponse(notification)
	return &resp, nil
}

func (s *NotificationService) CreateTemplate(ctx context.Context, req dto.CreateTemplateRequest) (*dto.TemplateResponse, error) {
	channel, err := valueobject.NewChannel(req.Channel)
	if err != nil {
		return nil, err
	}

	tmpl := entity.NewTemplate(req.Name, channel, req.Subject, req.Body)
	if err := s.templateRepo.Create(ctx, tmpl); err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	resp := dto.ToTemplateResponse(tmpl)
	return &resp, nil
}

func (s *NotificationService) GetTemplate(ctx context.Context, id string) (*dto.TemplateResponse, error) {
	templateID, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid template id: %w", err)
	}

	tmpl, err := s.templateRepo.FindByID(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	resp := dto.ToTemplateResponse(tmpl)
	return &resp, nil
}

func (s *NotificationService) ListTemplates(ctx context.Context, page, pageSize int) (*dto.PaginatedTemplateResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	templates, total, err := s.templateRepo.FindAll(ctx, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch templates: %w", err)
	}

	var items []dto.TemplateResponse
	for _, t := range templates {
		items = append(items, dto.ToTemplateResponse(t))
	}

	return &dto.PaginatedTemplateResponse{
		Templates: items,
		Total:     total,
		Page:      page,
		PageSize:  pageSize,
	}, nil
}
