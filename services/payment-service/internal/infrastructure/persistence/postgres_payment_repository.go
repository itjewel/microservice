package persistence

import (
	"context"

	"github.com/google/uuid"
	"github.com/microservice-project/payment-service/internal/domain/entity"
	"github.com/microservice-project/payment-service/internal/domain/repository"
	"gorm.io/gorm"
)

type PostgresPaymentRepository struct {
	db *gorm.DB
}

func NewPostgresPaymentRepository(db *gorm.DB) repository.PaymentRepository {
	return &PostgresPaymentRepository{db: db}
}

func (r *PostgresPaymentRepository) Create(ctx context.Context, payment *entity.Payment) error {
	return r.db.WithContext(ctx).Create(payment).Error
}

func (r *PostgresPaymentRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Payment, error) {
	var payment entity.Payment
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&payment).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *PostgresPaymentRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.Payment, error) {
	var payments []*entity.Payment
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&payments).Error
	if err != nil {
		return nil, err
	}
	return payments, nil
}

func (r *PostgresPaymentRepository) FindByOrderID(ctx context.Context, orderID uuid.UUID) (*entity.Payment, error) {
	var payment entity.Payment
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).First(&payment).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *PostgresPaymentRepository) Update(ctx context.Context, payment *entity.Payment) error {
	return r.db.WithContext(ctx).Save(payment).Error
}

type PostgresPaymentMethodRepository struct {
	db *gorm.DB
}

func NewPostgresPaymentMethodRepository(db *gorm.DB) repository.PaymentMethodRepository {
	return &PostgresPaymentMethodRepository{db: db}
}

func (r *PostgresPaymentMethodRepository) Create(ctx context.Context, method *entity.PaymentMethod) error {
	return r.db.WithContext(ctx).Create(method).Error
}

func (r *PostgresPaymentMethodRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.PaymentMethod, error) {
	var method entity.PaymentMethod
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&method).Error
	if err != nil {
		return nil, err
	}
	return &method, nil
}

func (r *PostgresPaymentMethodRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]*entity.PaymentMethod, error) {
	var methods []*entity.PaymentMethod
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&methods).Error
	if err != nil {
		return nil, err
	}
	return methods, nil
}

func (r *PostgresPaymentMethodRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.PaymentMethod{}).Error
}

func (r *PostgresPaymentMethodRepository) ClearDefaultByUserID(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&entity.PaymentMethod{}).
		Where("user_id = ? AND is_default = ?", userID, true).
		Update("is_default", false).Error
}
