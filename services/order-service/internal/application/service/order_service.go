package service

import (
	"context"
	"errors"
	"log"
	"math"

	"github.com/google/uuid"
	"github.com/microservice-project/order-service/internal/application/dto"
	"github.com/microservice-project/order-service/internal/domain/entity"
	"github.com/microservice-project/order-service/internal/domain/repository"
	"github.com/microservice-project/order-service/internal/domain/valueobject"
	"github.com/microservice-project/order-service/internal/infrastructure/grpcclient"
	"github.com/microservice-project/order-service/internal/infrastructure/rabbitmq"
)

type OrderService struct {
	orderRepo     repository.OrderRepository
	paymentClient *grpcclient.PaymentClient
	publisher     *rabbitmq.Publisher
}

func NewOrderService(orderRepo repository.OrderRepository, paymentClient *grpcclient.PaymentClient, publisher *rabbitmq.Publisher) *OrderService {
	return &OrderService{
		orderRepo:     orderRepo,
		paymentClient: paymentClient,
		publisher:     publisher,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, userID uuid.UUID, req dto.CreateOrderRequest) (*dto.OrderResponse, error) {
	shippingID := uuid.Nil
	if req.ShippingAddressID != "" {
		parsed, err := uuid.Parse(req.ShippingAddressID)
		if err != nil {
			return nil, errors.New("invalid shipping address ID")
		}
		shippingID = parsed
	}

	order, err := entity.NewOrder(userID, req.Currency, shippingID, req.Notes)
	if err != nil {
		return nil, err
	}

	for _, itemDTO := range req.Items {
		productID, err := uuid.Parse(itemDTO.ProductID)
		if err != nil {
			return nil, errors.New("invalid product ID: " + itemDTO.ProductID)
		}

		item, err := entity.NewOrderItem(productID, itemDTO.ProductName, itemDTO.Quantity, itemDTO.UnitPrice)
		if err != nil {
			return nil, err
		}

		if err := order.AddItem(item); err != nil {
			return nil, err
		}
	}

	// --- gRPC: Call Payment Service to process payment ---
	if req.PaymentMethodID != "" && s.paymentClient != nil {
		log.Printf("[Order] Calling Payment Service via gRPC for order %s", order.ID)

		paymentResp, err := s.paymentClient.ProcessPayment(
			ctx,
			order.ID.String(),
			userID.String(),
			order.TotalAmount,
			order.Currency,
			req.PaymentMethodID,
			"Payment for order "+order.ID.String(),
		)
		if err != nil {
			log.Printf("[Order] gRPC call to Payment Service failed: %v", err)
			return nil, errors.New("payment processing failed: " + err.Error())
		}

		if !paymentResp.Success {
			log.Printf("[Order] Payment rejected: %s", paymentResp.Message)
			return nil, errors.New("payment rejected: " + paymentResp.Message)
		}

		paymentID, _ := uuid.Parse(paymentResp.PaymentId)
		order.SetPaymentID(paymentID)
		order.UpdateStatus(valueobject.OrderStatusConfirmed)
		log.Printf("[Order] Payment processed: payment_id=%s, transaction=%s", paymentResp.PaymentId, paymentResp.TransactionId)
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}

	// --- RabbitMQ: Publish OrderCreated event ---
	if s.publisher != nil {
		eventData := map[string]interface{}{
			"order_id":     order.ID.String(),
			"user_id":      userID.String(),
			"total_amount": order.TotalAmount,
			"currency":     order.Currency,
			"status":       string(order.Status),
			"item_count":   len(order.Items),
		}
		if err := s.publisher.Publish("created", eventData); err != nil {
			log.Printf("[Order] Failed to publish OrderCreated event: %v", err)
		}
	}

	response := dto.ToOrderResponse(order)
	return &response, nil
}

func (s *OrderService) GetOrderByID(ctx context.Context, orderID uuid.UUID) (*dto.OrderResponse, error) {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	response := dto.ToOrderResponse(order)
	return &response, nil
}

func (s *OrderService) GetOrdersByUserID(ctx context.Context, userID uuid.UUID, page, limit int) (*dto.OrderListResponse, error) {
	orders, total, err := s.orderRepo.FindByUserID(ctx, userID, page, limit)
	if err != nil {
		return nil, err
	}

	orderResponses := make([]dto.OrderResponse, 0, len(orders))
	for _, order := range orders {
		orderResponses = append(orderResponses, dto.ToOrderResponse(&order))
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &dto.OrderListResponse{
		Orders:     orderResponses,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *OrderService) UpdateOrderStatus(ctx context.Context, orderID uuid.UUID, statusStr string) (*dto.OrderResponse, error) {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	oldStatus := string(order.Status)

	newStatus, err := valueobject.NewOrderStatus(statusStr)
	if err != nil {
		return nil, err
	}

	if err := order.UpdateStatus(newStatus); err != nil {
		return nil, err
	}

	if err := s.orderRepo.Update(ctx, order); err != nil {
		return nil, err
	}

	// --- RabbitMQ: Publish OrderStatusUpdated event ---
	if s.publisher != nil {
		eventData := map[string]interface{}{
			"order_id":   order.ID.String(),
			"user_id":    order.UserID.String(),
			"old_status": oldStatus,
			"new_status": statusStr,
		}
		if err := s.publisher.Publish("status_updated", eventData); err != nil {
			log.Printf("[Order] Failed to publish status_updated event: %v", err)
		}
	}

	response := dto.ToOrderResponse(order)
	return &response, nil
}

func (s *OrderService) CancelOrder(ctx context.Context, orderID uuid.UUID) (*dto.OrderResponse, error) {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	oldStatus := string(order.Status)

	if err := order.Cancel(); err != nil {
		return nil, err
	}

	if err := s.orderRepo.Update(ctx, order); err != nil {
		return nil, err
	}

	// --- RabbitMQ: Publish OrderCancelled event ---
	if s.publisher != nil {
		eventData := map[string]interface{}{
			"order_id":   order.ID.String(),
			"user_id":    order.UserID.String(),
			"old_status": oldStatus,
			"new_status": "cancelled",
		}
		if err := s.publisher.Publish("cancelled", eventData); err != nil {
			log.Printf("[Order] Failed to publish cancelled event: %v", err)
		}
	}

	response := dto.ToOrderResponse(order)
	return &response, nil
}

func (s *OrderService) GetOrderItems(ctx context.Context, orderID uuid.UUID) ([]dto.OrderItemResponse, error) {
	_, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	items, err := s.orderRepo.FindItemsByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.OrderItemResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, dto.ToOrderItemResponse(&item))
	}

	return responses, nil
}
