package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/microservice-project/user-service/internal/domain/valueobject"
)

type UserProfile struct {
	ID          uuid.UUID              `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID      uuid.UUID              `gorm:"type:uuid;uniqueIndex;not null"`
	FirstName   string                 `gorm:"type:varchar(100);not null"`
	LastName    string                 `gorm:"type:varchar(100);not null"`
	Phone       valueobject.Phone      `gorm:"type:varchar(20)"`
	DateOfBirth *time.Time             `gorm:"type:date"`
	AvatarURL   string                 `gorm:"type:varchar(500)"`
	Bio         string                 `gorm:"type:text"`
	Addresses   []Address              `gorm:"foreignKey:UserID;references:UserID"`
	CreatedAt   time.Time              `gorm:"autoCreateTime"`
	UpdatedAt   time.Time              `gorm:"autoUpdateTime"`
}

func (UserProfile) TableName() string {
	return "user_profiles"
}

func NewUserProfile(userID uuid.UUID, firstName, lastName string) (*UserProfile, error) {
	if firstName == "" {
		return nil, ErrFirstNameRequired
	}
	if lastName == "" {
		return nil, ErrLastNameRequired
	}

	return &UserProfile{
		ID:        uuid.New(),
		UserID:    userID,
		FirstName: firstName,
		LastName:  lastName,
	}, nil
}

func (u *UserProfile) UpdatePhone(phone string) error {
	p, err := valueobject.NewPhone(phone)
	if err != nil {
		return err
	}
	u.Phone = p
	return nil
}

func (u *UserProfile) FullName() string {
	return u.FirstName + " " + u.LastName
}
