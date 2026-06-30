package persistence

import (
	"context"

	"github.com/google/uuid"
	"github.com/microservice-project/user-service/internal/domain/entity"
	"gorm.io/gorm"
)

type PostgresUserRepository struct {
	db *gorm.DB
}

func NewPostgresUserRepository(db *gorm.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) Create(ctx context.Context, profile *entity.UserProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.UserProfile, error) {
	var profile entity.UserProfile
	err := r.db.WithContext(ctx).Preload("Addresses").Where("id = ?", id).First(&profile).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, entity.ErrUserNotFound
		}
		return nil, err
	}
	return &profile, nil
}

func (r *PostgresUserRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*entity.UserProfile, error) {
	var profile entity.UserProfile
	err := r.db.WithContext(ctx).Preload("Addresses").Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, entity.ErrUserNotFound
		}
		return nil, err
	}
	return &profile, nil
}

func (r *PostgresUserRepository) Update(ctx context.Context, profile *entity.UserProfile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

func (r *PostgresUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.UserProfile{}).Error
}

func (r *PostgresUserRepository) List(ctx context.Context, offset, limit int) ([]entity.UserProfile, int64, error) {
	var profiles []entity.UserProfile
	var total int64

	err := r.db.WithContext(ctx).Model(&entity.UserProfile{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Preload("Addresses").Offset(offset).Limit(limit).
		Order("created_at DESC").Find(&profiles).Error
	if err != nil {
		return nil, 0, err
	}

	return profiles, total, nil
}

type PostgresAddressRepository struct {
	db *gorm.DB
}

func NewPostgresAddressRepository(db *gorm.DB) *PostgresAddressRepository {
	return &PostgresAddressRepository{db: db}
}

func (r *PostgresAddressRepository) Create(ctx context.Context, address *entity.Address) error {
	return r.db.WithContext(ctx).Create(address).Error
}

func (r *PostgresAddressRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Address, error) {
	var address entity.Address
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&address).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, entity.ErrAddressNotFound
		}
		return nil, err
	}
	return &address, nil
}

func (r *PostgresAddressRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]entity.Address, error) {
	var addresses []entity.Address
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("is_default DESC, created_at DESC").Find(&addresses).Error
	if err != nil {
		return nil, err
	}
	return addresses, nil
}

func (r *PostgresAddressRepository) Update(ctx context.Context, address *entity.Address) error {
	return r.db.WithContext(ctx).Save(address).Error
}

func (r *PostgresAddressRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.Address{}).Error
}

func (r *PostgresAddressRepository) SetDefault(ctx context.Context, userID, addressID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&entity.Address{}).
			Where("user_id = ?", userID).
			Update("is_default", false).Error; err != nil {
			return err
		}
		return tx.Model(&entity.Address{}).
			Where("id = ? AND user_id = ?", addressID, userID).
			Update("is_default", true).Error
	})
}
