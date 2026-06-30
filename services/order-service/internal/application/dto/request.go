package dto

type CreateOrderRequest struct {
	Currency          string               `json:"currency" binding:"omitempty,len=3"`
	ShippingAddressID string               `json:"shipping_address_id" binding:"omitempty,uuid"`
	PaymentMethodID   string               `json:"payment_method_id" binding:"omitempty"`
	Notes             string               `json:"notes" binding:"omitempty,max=500"`
	Items             []CreateOrderItemDTO `json:"items" binding:"required,min=1,dive"`
}

type CreateOrderItemDTO struct {
	ProductID   string  `json:"product_id" binding:"required,uuid"`
	ProductName string  `json:"product_name" binding:"required,min=1,max=255"`
	Quantity    int     `json:"quantity" binding:"required,min=1"`
	UnitPrice   float64 `json:"unit_price" binding:"required,gt=0"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type PaginationRequest struct {
	Page  int `form:"page" binding:"omitempty,min=1"`
	Limit int `form:"limit" binding:"omitempty,min=1,max=100"`
}

func (p *PaginationRequest) SetDefaults() {
	if p.Page == 0 {
		p.Page = 1
	}
	if p.Limit == 0 {
		p.Limit = 10
	}
}
