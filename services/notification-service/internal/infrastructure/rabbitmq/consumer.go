package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/microservice-project/notification-service/internal/application/dto"
	"github.com/microservice-project/notification-service/internal/application/service"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Event struct {
	Type      string          `json:"type"`
	Source    string          `json:"source"`
	Data      json.RawMessage `json:"data"`
	Timestamp time.Time       `json:"timestamp"`
}

type OrderCreatedData struct {
	OrderID     string  `json:"order_id"`
	UserID      string  `json:"user_id"`
	TotalAmount float64 `json:"total_amount"`
	Currency    string  `json:"currency"`
	Status      string  `json:"status"`
	ItemCount   int     `json:"item_count"`
}

type PaymentCompletedData struct {
	PaymentID     string  `json:"payment_id"`
	OrderID       string  `json:"order_id"`
	UserID        string  `json:"user_id"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	TransactionID string  `json:"transaction_id"`
	Status        string  `json:"status"`
}

type PaymentRefundedData struct {
	PaymentID string `json:"payment_id"`
	OrderID   string `json:"order_id"`
	UserID    string `json:"user_id"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Status    string  `json:"status"`
}

type OrderStatusData struct {
	OrderID   string `json:"order_id"`
	UserID    string `json:"user_id"`
	OldStatus string `json:"old_status"`
	NewStatus string `json:"new_status"`
}

type Consumer struct {
	conn                *amqp.Connection
	channel             *amqp.Channel
	notificationService *service.NotificationService
}

func NewConsumer(amqpURL string, notificationService *service.NotificationService) (*Consumer, error) {
	var conn *amqp.Connection
	var err error

	for i := 0; i < 10; i++ {
		conn, err = amqp.Dial(amqpURL)
		if err == nil {
			break
		}
		log.Printf("[RabbitMQ] Connection attempt %d failed: %v. Retrying...", i+1, err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ after retries: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	err = ch.ExchangeDeclare(
		"microservice_events",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	log.Println("[RabbitMQ] Notification consumer connected")
	return &Consumer{conn: conn, channel: ch, notificationService: notificationService}, nil
}

func (c *Consumer) Start(ctx context.Context) error {
	q, err := c.channel.QueueDeclare(
		"notification_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	bindings := []string{
		"order.created",
		"order.status_updated",
		"order.cancelled",
		"payment.completed",
		"payment.refunded",
	}

	for _, key := range bindings {
		err = c.channel.QueueBind(q.Name, key, "microservice_events", false, nil)
		if err != nil {
			return fmt.Errorf("failed to bind queue with key %s: %w", key, err)
		}
		log.Printf("[RabbitMQ] Bound to routing key: %s", key)
	}

	msgs, err := c.channel.Consume(
		q.Name,
		"notification-consumer",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	log.Println("[RabbitMQ] Notification consumer started, waiting for events...")

	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Println("[RabbitMQ] Consumer stopped")
				return
			case msg, ok := <-msgs:
				if !ok {
					log.Println("[RabbitMQ] Channel closed")
					return
				}
				c.handleMessage(msg)
			}
		}
	}()

	return nil
}

func (c *Consumer) handleMessage(msg amqp.Delivery) {
	log.Printf("[RabbitMQ] Received event: routing_key=%s", msg.RoutingKey)

	var event Event
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		log.Printf("[RabbitMQ] Failed to unmarshal event: %v", err)
		msg.Nack(false, false)
		return
	}

	var err error
	switch event.Type {
	case "created":
		if event.Source == "order-service" {
			err = c.handleOrderCreated(event.Data)
		}
	case "status_updated":
		err = c.handleOrderStatusUpdated(event.Data)
	case "cancelled":
		err = c.handleOrderCancelled(event.Data)
	case "completed":
		if event.Source == "payment-service" {
			err = c.handlePaymentCompleted(event.Data)
		}
	case "refunded":
		err = c.handlePaymentRefunded(event.Data)
	default:
		log.Printf("[RabbitMQ] Unknown event type: %s from %s", event.Type, event.Source)
	}

	if err != nil {
		log.Printf("[RabbitMQ] Failed to handle event %s: %v", event.Type, err)
		msg.Nack(false, true)
		return
	}

	msg.Ack(false)
}

func (c *Consumer) handleOrderCreated(data json.RawMessage) error {
	var orderData OrderCreatedData
	if err := json.Unmarshal(data, &orderData); err != nil {
		return fmt.Errorf("failed to unmarshal order created data: %w", err)
	}

	log.Printf("[Event] Order Created: order_id=%s, user_id=%s, amount=%.2f %s",
		orderData.OrderID, orderData.UserID, orderData.TotalAmount, orderData.Currency)

	req := dto.SendNotificationRequest{
		UserID:  orderData.UserID,
		Channel: "email",
		Title:   "Order Confirmation",
		Body: fmt.Sprintf(
			"Your order %s has been placed successfully! Total: %.2f %s (%d items)",
			orderData.OrderID, orderData.TotalAmount, orderData.Currency, orderData.ItemCount,
		),
		Metadata: map[string]interface{}{
			"order_id": orderData.OrderID,
			"event":    "order_created",
		},
	}

	_, err := c.notificationService.SendNotification(context.Background(), req)
	return err
}

func (c *Consumer) handleOrderStatusUpdated(data json.RawMessage) error {
	var statusData OrderStatusData
	if err := json.Unmarshal(data, &statusData); err != nil {
		return fmt.Errorf("failed to unmarshal order status data: %w", err)
	}

	log.Printf("[Event] Order Status Updated: order_id=%s, %s → %s",
		statusData.OrderID, statusData.OldStatus, statusData.NewStatus)

	req := dto.SendNotificationRequest{
		UserID:  statusData.UserID,
		Channel: "email",
		Title:   "Order Status Update",
		Body: fmt.Sprintf(
			"Your order %s status changed from %s to %s.",
			statusData.OrderID, statusData.OldStatus, statusData.NewStatus,
		),
		Metadata: map[string]interface{}{
			"order_id":   statusData.OrderID,
			"event":      "order_status_updated",
			"new_status": statusData.NewStatus,
		},
	}

	_, err := c.notificationService.SendNotification(context.Background(), req)
	return err
}

func (c *Consumer) handleOrderCancelled(data json.RawMessage) error {
	var statusData OrderStatusData
	if err := json.Unmarshal(data, &statusData); err != nil {
		return fmt.Errorf("failed to unmarshal order cancelled data: %w", err)
	}

	log.Printf("[Event] Order Cancelled: order_id=%s, user_id=%s", statusData.OrderID, statusData.UserID)

	req := dto.SendNotificationRequest{
		UserID:  statusData.UserID,
		Channel: "email",
		Title:   "Order Cancelled",
		Body:    fmt.Sprintf("Your order %s has been cancelled.", statusData.OrderID),
		Metadata: map[string]interface{}{
			"order_id": statusData.OrderID,
			"event":    "order_cancelled",
		},
	}

	_, err := c.notificationService.SendNotification(context.Background(), req)
	return err
}

func (c *Consumer) handlePaymentCompleted(data json.RawMessage) error {
	var paymentData PaymentCompletedData
	if err := json.Unmarshal(data, &paymentData); err != nil {
		return fmt.Errorf("failed to unmarshal payment completed data: %w", err)
	}

	log.Printf("[Event] Payment Completed: payment_id=%s, order_id=%s, amount=%.2f %s",
		paymentData.PaymentID, paymentData.OrderID, paymentData.Amount, paymentData.Currency)

	req := dto.SendNotificationRequest{
		UserID:  paymentData.UserID,
		Channel: "email",
		Title:   "Payment Confirmation",
		Body: fmt.Sprintf(
			"Payment of %.2f %s for order %s completed successfully. Transaction ID: %s",
			paymentData.Amount, paymentData.Currency, paymentData.OrderID, paymentData.TransactionID,
		),
		Metadata: map[string]interface{}{
			"payment_id":     paymentData.PaymentID,
			"order_id":       paymentData.OrderID,
			"transaction_id": paymentData.TransactionID,
			"event":          "payment_completed",
		},
	}

	_, err := c.notificationService.SendNotification(context.Background(), req)
	return err
}

func (c *Consumer) handlePaymentRefunded(data json.RawMessage) error {
	var refundData PaymentRefundedData
	if err := json.Unmarshal(data, &refundData); err != nil {
		return fmt.Errorf("failed to unmarshal payment refunded data: %w", err)
	}

	log.Printf("[Event] Payment Refunded: payment_id=%s, order_id=%s", refundData.PaymentID, refundData.OrderID)

	req := dto.SendNotificationRequest{
		UserID:  refundData.UserID,
		Channel: "email",
		Title:   "Refund Processed",
		Body: fmt.Sprintf(
			"Your refund of %.2f %s for order %s has been processed.",
			refundData.Amount, refundData.Currency, refundData.OrderID,
		),
		Metadata: map[string]interface{}{
			"payment_id": refundData.PaymentID,
			"order_id":   refundData.OrderID,
			"event":      "payment_refunded",
		},
	}

	_, err := c.notificationService.SendNotification(context.Background(), req)
	return err
}

func (c *Consumer) Close() {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}
