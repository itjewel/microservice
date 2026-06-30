package grpcclient

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/microservice-project/order-service/proto/pb"
)

type PaymentClient struct {
	conn   *grpc.ClientConn
	client pb.PaymentGrpcServiceClient
}

func NewPaymentClient(address string) (*PaymentClient, error) {
	var conn *grpc.ClientConn
	var err error

	for i := 0; i < 10; i++ {
		conn, err = grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err == nil {
			break
		}
		log.Printf("[gRPC] Connection attempt %d to payment service failed: %v. Retrying...", i+1, err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to connect to payment service: %w", err)
	}

	client := pb.NewPaymentGrpcServiceClient(conn)
	log.Printf("[gRPC] Connected to Payment Service at %s", address)

	return &PaymentClient{conn: conn, client: client}, nil
}

func (c *PaymentClient) ProcessPayment(ctx context.Context, orderID, userID string, amount float64, currency, paymentMethodID, description string) (*pb.ProcessPaymentResponse, error) {
	log.Printf("[gRPC] Calling Payment Service: ProcessPayment for order %s", orderID)

	resp, err := c.client.ProcessPayment(ctx, &pb.ProcessPaymentRequest{
		OrderId:         orderID,
		UserId:          userID,
		Amount:          amount,
		Currency:        currency,
		PaymentMethodId: paymentMethodID,
		Description:     description,
	})
	if err != nil {
		return nil, fmt.Errorf("gRPC call failed: %w", err)
	}

	log.Printf("[gRPC] Payment Service responded: success=%v, payment_id=%s, status=%s",
		resp.Success, resp.PaymentId, resp.Status)

	return resp, nil
}

func (c *PaymentClient) GetPayment(ctx context.Context, paymentID string) (*pb.GetPaymentResponse, error) {
	return c.client.GetPayment(ctx, &pb.GetPaymentRequest{
		PaymentId: paymentID,
	})
}

func (c *PaymentClient) RefundPayment(ctx context.Context, paymentID, userID string) (*pb.RefundPaymentResponse, error) {
	return c.client.RefundPayment(ctx, &pb.RefundPaymentRequest{
		PaymentId: paymentID,
		UserId:    userID,
	})
}

func (c *PaymentClient) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}
