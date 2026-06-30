package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/microservice-project/notification-service/internal/domain/entity"
)

type NotificationRepository interface {
	Create(ctx context.Context, notification *entity.Notification) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Notification, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, page, pageSize int) ([]*entity.Notification, int64, error)
	Update(ctx context.Context, notification *entity.Notification) error
}

type TemplateRepository interface {
	Create(ctx context.Context, template *entity.Template) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Template, error)
	FindByName(ctx context.Context, name string) (*entity.Template, error)
	FindAll(ctx context.Context, page, pageSize int) ([]*entity.Template, int64, error)
	Update(ctx context.Context, template *entity.Template) error
}

type NotificationSender interface {
	Send(ctx context.Context, notification *entity.Notification) error
}
