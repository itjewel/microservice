package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusPending    PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusCompleted  PaymentStatus = "completed"
	PaymentStatusFailed     PaymentStatus = "failed"
	PaymentStatusRefunded   PaymentStatus = "refunded"
)

var (
	ErrInvalidPaymentStatus = errors.New("invalid payment status")
	ErrPaymentNotRefundable = errors.New("payment cannot be refunded")
	ErrPaymentAlreadyProcessed = errors.New("payment already processed")
)

type Payment struct {
	ID              uuid.UUID     `gorm:"type:uuid;primary_key"`
	OrderID         uuid.UUID     `gorm:"type:uuid;index"`
	UserID          uuid.UUID     `gorm:"type:uuid;index"`
	Amount          float64       `gorm:"not null"`
	Currency        string        `gorm:"type:varchar(3);not null"`
	Status          PaymentStatus `gorm:"type:varchar(20);not null;default:'pending'"`
	PaymentMethodID uuid.UUID     `gorm:"type:uuid"`
	TransactionID   string        `gorm:"type:varchar(100);uniqueIndex"`
	Description     string        `gorm:"type:varchar(500)"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func NewPayment(orderID, userID, paymentMethodID uuid.UUID, amount float64, currency, description string) *Payment {
	return &Payment{
		ID:              uuid.New(),
		OrderID:         orderID,
		UserID:          userID,
		Amount:          amount,
		Currency:        currency,
		Status:          PaymentStatusPending,
		PaymentMethodID: paymentMethodID,
		TransactionID:   uuid.New().String(),
		Description:     description,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
}

func (p *Payment) MarkProcessing() error {
	if p.Status != PaymentStatusPending {
		return ErrPaymentAlreadyProcessed
	}
	p.Status = PaymentStatusProcessing
	p.UpdatedAt = time.Now()
	return nil
}

func (p *Payment) MarkCompleted() error {
	if p.Status != PaymentStatusPending && p.Status != PaymentStatusProcessing {
		return ErrPaymentAlreadyProcessed
	}
	p.Status = PaymentStatusCompleted
	p.UpdatedAt = time.Now()
	return nil
}

func (p *Payment) MarkFailed() {
	p.Status = PaymentStatusFailed
	p.UpdatedAt = time.Now()
}

func (p *Payment) Refund() error {
	if p.Status != PaymentStatusCompleted {
		return ErrPaymentNotRefundable
	}
	p.Status = PaymentStatusRefunded
	p.UpdatedAt = time.Now()
	return nil
}

func (p *Payment) IsRefundable() bool {
	return p.Status == PaymentStatusCompleted
}
