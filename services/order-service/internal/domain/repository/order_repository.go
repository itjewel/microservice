package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/microservice-project/order-service/internal/domain/entity"
)

type OrderRepository interface {
	Create(ctx context.Context, order *entity.Order) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Order, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, page, limit int) ([]entity.Order, int64, error)
	Update(ctx context.Context, order *entity.Order) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindItemsByOrderID(ctx context.Context, orderID uuid.UUID) ([]entity.OrderItem, error)
	AddItem(ctx context.Context, item *entity.OrderItem) error
	RemoveItem(ctx context.Context, itemID uuid.UUID) error
}
