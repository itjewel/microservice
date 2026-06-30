package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type OrderItem struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key"`
	OrderID     uuid.UUID `json:"order_id" gorm:"type:uuid;not null;index"`
	ProductID   uuid.UUID `json:"product_id" gorm:"type:uuid;not null"`
	ProductName string    `json:"product_name" gorm:"type:varchar(255);not null"`
	Quantity    int       `json:"quantity" gorm:"not null"`
	UnitPrice   float64   `json:"unit_price" gorm:"type:decimal(10,2);not null"`
	TotalPrice  float64   `json:"total_price" gorm:"type:decimal(10,2);not null"`
	CreatedAt   time.Time `json:"created_at"`
}

func NewOrderItem(productID uuid.UUID, productName string, quantity int, unitPrice float64) (*OrderItem, error) {
	if productName == "" {
		return nil, errors.New("product name is required")
	}
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than zero")
	}
	if unitPrice < 0 {
		return nil, errors.New("unit price cannot be negative")
	}

	return &OrderItem{
		ID:          uuid.New(),
		ProductID:   productID,
		ProductName: productName,
		Quantity:    quantity,
		UnitPrice:   unitPrice,
		TotalPrice:  float64(quantity) * unitPrice,
		CreatedAt:   time.Now(),
	}, nil
}

func (i *OrderItem) UpdateQuantity(quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}
	i.Quantity = quantity
	i.TotalPrice = float64(quantity) * i.UnitPrice
	return nil
}
