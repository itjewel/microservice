package dto

import (
	"time"

	"github.com/microservice-project/payment-service/internal/domain/entity"
)

type PaymentResponse struct {
	ID              string  `json:"id"`
	OrderID         string  `json:"order_id"`
	UserID          string  `json:"user_id"`
	Amount          float64 `json:"amount"`
	Currency        string  `json:"currency"`
	Status          string  `json:"status"`
	PaymentMethodID string  `json:"payment_method_id"`
	TransactionID   string  `json:"transaction_id"`
	Description     string  `json:"description"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type PaymentMethodResponse struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	Type          string    `json:"type"`
	Provider      string    `json:"provider"`
	AccountNumber string    `json:"account_number"`
	IsDefault     bool      `json:"is_default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func ToPaymentResponse(p *entity.Payment) *PaymentResponse {
	return &PaymentResponse{
		ID:              p.ID.String(),
		OrderID:         p.OrderID.String(),
		UserID:          p.UserID.String(),
		Amount:          p.Amount,
		Currency:        p.Currency,
		Status:          string(p.Status),
		PaymentMethodID: p.PaymentMethodID.String(),
		TransactionID:   p.TransactionID,
		Description:     p.Description,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}
}

func ToPaymentListResponse(payments []*entity.Payment) []*PaymentResponse {
	responses := make([]*PaymentResponse, len(payments))
	for i, p := range payments {
		responses[i] = ToPaymentResponse(p)
	}
	return responses
}

func ToPaymentMethodResponse(pm *entity.PaymentMethod) *PaymentMethodResponse {
	return &PaymentMethodResponse{
		ID:            pm.ID.String(),
		UserID:        pm.UserID.String(),
		Type:          string(pm.Type),
		Provider:      pm.Provider,
		AccountNumber: pm.AccountNumber,
		IsDefault:     pm.IsDefault,
		CreatedAt:     pm.CreatedAt,
		UpdatedAt:     pm.UpdatedAt,
	}
}

func ToPaymentMethodListResponse(methods []*entity.PaymentMethod) []*PaymentMethodResponse {
	responses := make([]*PaymentMethodResponse, len(methods))
	for i, pm := range methods {
		responses[i] = ToPaymentMethodResponse(pm)
	}
	return responses
}
