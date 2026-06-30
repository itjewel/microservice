package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/microservice-project/payment-service/internal/domain/entity"
)

type PaymentRepository interface {
	Create(ctx context.Context, payment *entity.Payment) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Payment, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.Payment, error)
	FindByOrderID(ctx context.Context, orderID uuid.UUID) (*entity.Payment, error)
	Update(ctx context.Context, payment *entity.Payment) error
}

type PaymentMethodRepository interface {
	Create(ctx context.Context, method *entity.PaymentMethod) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.PaymentMethod, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.PaymentMethod, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ClearDefaultByUserID(ctx context.Context, userID uuid.UUID) error
}
