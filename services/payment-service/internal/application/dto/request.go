package dto

type CreatePaymentRequest struct {
	OrderID         string  `json:"order_id" binding:"required"`
	Amount          float64 `json:"amount" binding:"required,gt=0"`
	Currency        string  `json:"currency" binding:"required,len=3"`
	PaymentMethodID string  `json:"payment_method_id" binding:"required"`
	Description     string  `json:"description"`
}

type CreatePaymentMethodRequest struct {
	Type          string `json:"type" binding:"required,oneof=card bank wallet"`
	Provider      string `json:"provider" binding:"required"`
	AccountNumber string `json:"account_number" binding:"required,min=4"`
	IsDefault     bool   `json:"is_default"`
}
