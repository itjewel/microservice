package entity

import (
	"time"

	"github.com/google/uuid"
)

type Address struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;index;not null"`
	Street    string    `gorm:"type:varchar(255);not null"`
	City      string    `gorm:"type:varchar(100);not null"`
	State     string    `gorm:"type:varchar(100)"`
	ZipCode   string    `gorm:"type:varchar(20)"`
	Country   string    `gorm:"type:varchar(100);not null"`
	IsDefault bool      `gorm:"default:false"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (Address) TableName() string {
	return "addresses"
}

func NewAddress(userID uuid.UUID, street, city, state, zipCode, country string, isDefault bool) (*Address, error) {
	if street == "" {
		return nil, ErrStreetRequired
	}
	if city == "" {
		return nil, ErrCityRequired
	}
	if country == "" {
		return nil, ErrCountryRequired
	}

	return &Address{
		ID:        uuid.New(),
		UserID:    userID,
		Street:    street,
		City:      city,
		State:     state,
		ZipCode:   zipCode,
		Country:   country,
		IsDefault: isDefault,
	}, nil
}
