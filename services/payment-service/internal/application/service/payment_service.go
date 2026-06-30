package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/microservice-project/payment-service/internal/application/dto"
	"github.com/microservice-project/payment-service/internal/domain/entity"
	"github.com/microservice-project/payment-service/internal/domain/repository"
	"github.com/microservice-project/payment-service/internal/domain/valueobject"
)

var (
	ErrPaymentNotFound       = errors.New("payment not found")
	ErrPaymentMethodNotFound = errors.New("payment method not found")
	ErrUnauthorized          = errors.New("unauthorized access")
)

type PaymentService struct {
	paymentRepo       repository.PaymentRepository
	paymentMethodRepo repository.PaymentMethodRepository
}

func NewPaymentService(paymentRepo repository.PaymentRepository, paymentMethodRepo repository.PaymentMethodRepository) *PaymentService {
	return &PaymentService{
		paymentRepo:       paymentRepo,
		paymentMethodRepo: paymentMethodRepo,
	}
}

func (s *PaymentService) CreatePayment(ctx context.Context, userID uuid.UUID, req *dto.CreatePaymentRequest) (*dto.PaymentResponse, error) {
	_, err := valueobject.NewMoney(req.Amount, req.Currency)
	if err != nil {
		return nil, err
	}

	orderID, err := uuid.Parse(req.OrderID)
	if err != nil {
		return nil, errors.New("invalid order ID")
	}

	paymentMethodID, err := uuid.Parse(req.PaymentMethodID)
	if err != nil {
		return nil, errors.New("invalid payment method ID")
	}

	method, err := s.paymentMethodRepo.FindByID(ctx, paymentMethodID)
	if err != nil {
		return nil, ErrPaymentMethodNotFound
	}
	if method.UserID != userID {
		return nil, ErrUnauthorized
	}

	payment := entity.NewPayment(orderID, userID, paymentMethodID, req.Amount, req.Currency, req.Description)

	if err := payment.MarkCompleted(); err != nil {
		payment.MarkFailed()
	}

	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		return nil, err
	}

	return dto.ToPaymentResponse(payment), nil
}

func (s *PaymentService) GetPaymentByID(ctx context.Context, userID, paymentID uuid.UUID) (*dto.PaymentResponse, error) {
	payment, err := s.paymentRepo.FindByID(ctx, paymentID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}

	if payment.UserID != userID {
		return nil, ErrUnauthorized
	}

	return dto.ToPaymentResponse(payment), nil
}

func (s *PaymentService) GetPaymentsByUserID(ctx context.Context, userID uuid.UUID) ([]*dto.PaymentResponse, error) {
	payments, err := s.paymentRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return dto.ToPaymentListResponse(payments), nil
}

func (s *PaymentService) RefundPayment(ctx context.Context, userID, paymentID uuid.UUID) (*dto.PaymentResponse, error) {
	payment, err := s.paymentRepo.FindByID(ctx, paymentID)
	if err != nil {
		return nil, ErrPaymentNotFound
	}

	if payment.UserID != userID {
		return nil, ErrUnauthorized
	}

	if err := payment.Refund(); err != nil {
		return nil, err
	}

	if err := s.paymentRepo.Update(ctx, payment); err != nil {
		return nil, err
	}

	return dto.ToPaymentResponse(payment), nil
}

func (s *PaymentService) CreatePaymentMethod(ctx context.Context, userID uuid.UUID, req *dto.CreatePaymentMethodRequest) (*dto.PaymentMethodResponse, error) {
	methodType := entity.PaymentMethodType(req.Type)

	method, err := entity.NewPaymentMethod(userID, methodType, req.Provider, req.AccountNumber, req.IsDefault)
	if err != nil {
		return nil, err
	}

	if req.IsDefault {
		if err := s.paymentMethodRepo.ClearDefaultByUserID(ctx, userID); err != nil {
			return nil, err
		}
	}

	if err := s.paymentMethodRepo.Create(ctx, method); err != nil {
		return nil, err
	}

	return dto.ToPaymentMethodResponse(method), nil
}

func (s *PaymentService) GetPaymentMethodsByUserID(ctx context.Context, userID uuid.UUID) ([]*dto.PaymentMethodResponse, error) {
	methods, err := s.paymentMethodRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return dto.ToPaymentMethodListResponse(methods), nil
}

func (s *PaymentService) DeletePaymentMethod(ctx context.Context, userID, methodID uuid.UUID) error {
	method, err := s.paymentMethodRepo.FindByID(ctx, methodID)
	if err != nil {
		return ErrPaymentMethodNotFound
	}

	if method.UserID != userID {
		return ErrUnauthorized
	}

	return s.paymentMethodRepo.Delete(ctx, methodID)
}
