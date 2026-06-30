package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type PaymentMethodType string

const (
	PaymentMethodCard   PaymentMethodType = "card"
	PaymentMethodBank   PaymentMethodType = "bank"
	PaymentMethodWallet PaymentMethodType = "wallet"
)

var ErrInvalidPaymentMethodType = errors.New("invalid payment method type: must be card, bank, or wallet")

type PaymentMethod struct {
	ID            uuid.UUID         `gorm:"type:uuid;primary_key"`
	UserID        uuid.UUID         `gorm:"type:uuid;index"`
	Type          PaymentMethodType `gorm:"type:varchar(20);not null"`
	Provider      string            `gorm:"type:varchar(50);not null"`
	AccountNumber string            `gorm:"type:varchar(4);not null"`
	IsDefault     bool              `gorm:"default:false"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func NewPaymentMethod(userID uuid.UUID, methodType PaymentMethodType, provider, accountNumber string, isDefault bool) (*PaymentMethod, error) {
	if err := validatePaymentMethodType(methodType); err != nil {
		return nil, err
	}

	last4 := accountNumber
	if len(accountNumber) > 4 {
		last4 = accountNumber[len(accountNumber)-4:]
	}

	return &PaymentMethod{
		ID:            uuid.New(),
		UserID:        userID,
		Type:          methodType,
		Provider:      provider,
		AccountNumber: last4,
		IsDefault:     isDefault,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}, nil
}

func validatePaymentMethodType(t PaymentMethodType) error {
	switch t {
	case PaymentMethodCard, PaymentMethodBank, PaymentMethodWallet:
		return nil
	default:
		return ErrInvalidPaymentMethodType
	}
}

func (pm *PaymentMethod) SetDefault(isDefault bool) {
	pm.IsDefault = isDefault
	pm.UpdatedAt = time.Now()
}
