package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/microservice-project/order-service/internal/domain/entity"
)

type OrderResponse struct {
	ID                uuid.UUID           `json:"id"`
	UserID            uuid.UUID           `json:"user_id"`
	Items             []OrderItemResponse `json:"items"`
	TotalAmount       float64             `json:"total_amount"`
	Currency          string              `json:"currency"`
	Status            string              `json:"status"`
	ShippingAddressID uuid.UUID           `json:"shipping_address_id"`
	PaymentID         uuid.UUID           `json:"payment_id"`
	Notes             string              `json:"notes"`
	CreatedAt         time.Time           `json:"created_at"`
	UpdatedAt         time.Time           `json:"updated_at"`
}

type OrderItemResponse struct {
	ID          uuid.UUID `json:"id"`
	OrderID     uuid.UUID `json:"order_id"`
	ProductID   uuid.UUID `json:"product_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
	UnitPrice   float64   `json:"unit_price"`
	TotalPrice  float64   `json:"total_price"`
	CreatedAt   time.Time `json:"created_at"`
}

type OrderListResponse struct {
	Orders     []OrderResponse `json:"orders"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	Limit      int             `json:"limit"`
	TotalPages int             `json:"total_pages"`
}

func ToOrderResponse(order *entity.Order) OrderResponse {
	items := make([]OrderItemResponse, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, ToOrderItemResponse(&item))
	}

	return OrderResponse{
		ID:                order.ID,
		UserID:            order.UserID,
		Items:             items,
		TotalAmount:       order.TotalAmount,
		Currency:          order.Currency,
		Status:            order.Status.String(),
		ShippingAddressID: order.ShippingAddressID,
		PaymentID:         order.PaymentID,
		Notes:             order.Notes,
		CreatedAt:         order.CreatedAt,
		UpdatedAt:         order.UpdatedAt,
	}
}

func ToOrderItemResponse(item *entity.OrderItem) OrderItemResponse {
	return OrderItemResponse{
		ID:          item.ID,
		OrderID:     item.OrderID,
		ProductID:   item.ProductID,
		ProductName: item.ProductName,
		Quantity:    item.Quantity,
		UnitPrice:   item.UnitPrice,
		TotalPrice:  item.TotalPrice,
		CreatedAt:   item.CreatedAt,
	}
}
