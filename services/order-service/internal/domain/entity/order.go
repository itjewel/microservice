package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/microservice-project/order-service/internal/domain/valueobject"
)

type Order struct {
	ID                uuid.UUID                 `json:"id" gorm:"type:uuid;primary_key"`
	UserID            uuid.UUID                 `json:"user_id" gorm:"type:uuid;not null;index"`
	Items             []OrderItem               `json:"items" gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE"`
	TotalAmount       float64                   `json:"total_amount" gorm:"type:decimal(10,2);not null;default:0"`
	Currency          string                    `json:"currency" gorm:"type:varchar(3);not null;default:'USD'"`
	Status            valueobject.OrderStatus   `json:"status" gorm:"type:varchar(20);not null;default:'pending'"`
	ShippingAddressID uuid.UUID                 `json:"shipping_address_id" gorm:"type:uuid"`
	PaymentID         uuid.UUID                 `json:"payment_id" gorm:"type:uuid"`
	Notes             string                    `json:"notes" gorm:"type:text"`
	CreatedAt         time.Time                 `json:"created_at"`
	UpdatedAt         time.Time                 `json:"updated_at"`
}

func NewOrder(userID uuid.UUID, currency string, shippingAddressID uuid.UUID, notes string) (*Order, error) {
	if userID == uuid.Nil {
		return nil, errors.New("user ID is required")
	}
	if currency == "" {
		currency = "USD"
	}

	now := time.Now()
	return &Order{
		ID:                uuid.New(),
		UserID:            userID,
		Items:             []OrderItem{},
		TotalAmount:       0,
		Currency:          currency,
		Status:            valueobject.OrderStatusPending,
		ShippingAddressID: shippingAddressID,
		Notes:             notes,
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}

func (o *Order) AddItem(item *OrderItem) error {
	if o.Status.IsTerminal() {
		return errors.New("cannot add items to a terminal order")
	}
	if o.Status != valueobject.OrderStatusPending {
		return errors.New("can only add items to pending orders")
	}

	item.OrderID = o.ID
	o.Items = append(o.Items, *item)
	o.CalculateTotal()
	o.UpdatedAt = time.Now()
	return nil
}

func (o *Order) RemoveItem(itemID uuid.UUID) error {
	if o.Status != valueobject.OrderStatusPending {
		return errors.New("can only remove items from pending orders")
	}

	found := false
	newItems := make([]OrderItem, 0, len(o.Items))
	for _, item := range o.Items {
		if item.ID == itemID {
			found = true
			continue
		}
		newItems = append(newItems, item)
	}

	if !found {
		return errors.New("item not found in order")
	}

	o.Items = newItems
	o.CalculateTotal()
	o.UpdatedAt = time.Now()
	return nil
}

func (o *Order) CalculateTotal() {
	var total float64
	for _, item := range o.Items {
		total += item.TotalPrice
	}
	o.TotalAmount = total
}

func (o *Order) Cancel() error {
	newStatus, err := o.Status.TransitionTo(valueobject.OrderStatusCancelled)
	if err != nil {
		return err
	}
	o.Status = newStatus
	o.UpdatedAt = time.Now()
	return nil
}

func (o *Order) UpdateStatus(status valueobject.OrderStatus) error {
	newStatus, err := o.Status.TransitionTo(status)
	if err != nil {
		return err
	}
	o.Status = newStatus
	o.UpdatedAt = time.Now()
	return nil
}

func (o *Order) SetPaymentID(paymentID uuid.UUID) {
	o.PaymentID = paymentID
	o.UpdatedAt = time.Now()
}
