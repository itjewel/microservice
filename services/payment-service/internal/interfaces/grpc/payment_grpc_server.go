package grpc

import (
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/microservice-project/payment-service/internal/application/dto"
	"github.com/microservice-project/payment-service/internal/application/service"
	pb "github.com/microservice-project/payment-service/proto/pb"
)

type PaymentGrpcServer struct {
	pb.UnimplementedPaymentGrpcServiceServer
	paymentService *service.PaymentService
}

func NewPaymentGrpcServer(paymentService *service.PaymentService) *PaymentGrpcServer {
	return &PaymentGrpcServer{
		paymentService: paymentService,
	}
}

func (s *PaymentGrpcServer) ProcessPayment(ctx context.Context, req *pb.ProcessPaymentRequest) (*pb.ProcessPaymentResponse, error) {
	log.Printf("[gRPC] ProcessPayment called: order_id=%s, user_id=%s, amount=%.2f %s",
		req.OrderId, req.UserId, req.Amount, req.Currency)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.ProcessPaymentResponse{
			Success: false,
			Message: "invalid user_id",
		}, nil
	}

	createReq := &dto.CreatePaymentRequest{
		OrderID:         req.OrderId,
		Amount:          req.Amount,
		Currency:        req.Currency,
		PaymentMethodID: req.PaymentMethodId,
		Description:     req.Description,
	}

	payment, err := s.paymentService.CreatePayment(ctx, userID, createReq)
	if err != nil {
		log.Printf("[gRPC] ProcessPayment failed: %v", err)
		return &pb.ProcessPaymentResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	log.Printf("[gRPC] ProcessPayment success: payment_id=%s, status=%s", payment.ID, payment.Status)
	return &pb.ProcessPaymentResponse{
		Success:       true,
		PaymentId:     payment.ID,
		TransactionId: payment.TransactionID,
		Status:        payment.Status,
		Message:       "payment processed successfully",
	}, nil
}

func (s *PaymentGrpcServer) GetPayment(ctx context.Context, req *pb.GetPaymentRequest) (*pb.GetPaymentResponse, error) {
	log.Printf("[gRPC] GetPayment called: payment_id=%s", req.PaymentId)

	paymentID, err := uuid.Parse(req.PaymentId)
	if err != nil {
		return nil, err
	}

	payment, err := s.paymentService.GetPaymentByID(ctx, uuid.Nil, paymentID)
	if err != nil {
		return nil, err
	}

	return &pb.GetPaymentResponse{
		PaymentId:     payment.ID,
		OrderId:       payment.OrderID,
		UserId:        payment.UserID,
		Amount:        payment.Amount,
		Currency:      payment.Currency,
		Status:        payment.Status,
		TransactionId: payment.TransactionID,
		CreatedAt:     payment.CreatedAt.String(),
	}, nil
}

func (s *PaymentGrpcServer) RefundPayment(ctx context.Context, req *pb.RefundPaymentRequest) (*pb.RefundPaymentResponse, error) {
	log.Printf("[gRPC] RefundPayment called: payment_id=%s, user_id=%s", req.PaymentId, req.UserId)

	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return &pb.RefundPaymentResponse{
			Success: false,
			Message: "invalid user_id",
		}, nil
	}

	paymentID, err := uuid.Parse(req.PaymentId)
	if err != nil {
		return &pb.RefundPaymentResponse{
			Success: false,
			Message: "invalid payment_id",
		}, nil
	}

	payment, err := s.paymentService.RefundPayment(ctx, userID, paymentID)
	if err != nil {
		return &pb.RefundPaymentResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.RefundPaymentResponse{
		Success: true,
		Status:  payment.Status,
		Message: "payment refunded successfully",
	}, nil
}
