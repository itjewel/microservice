package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/microservice-project/user-service/internal/domain/entity"
)

type ProfileResponse struct {
	ID          uuid.UUID          `json:"id"`
	UserID      uuid.UUID          `json:"user_id"`
	FirstName   string             `json:"first_name"`
	LastName    string             `json:"last_name"`
	FullName    string             `json:"full_name"`
	Phone       string             `json:"phone"`
	DateOfBirth *time.Time         `json:"date_of_birth,omitempty"`
	AvatarURL   string             `json:"avatar_url,omitempty"`
	Bio         string             `json:"bio,omitempty"`
	Addresses   []AddressResponse  `json:"addresses,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
}

type AddressResponse struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Street    string    `json:"street"`
	City      string    `json:"city"`
	State     string    `json:"state,omitempty"`
	ZipCode   string    `json:"zip_code,omitempty"`
	Country   string    `json:"country"`
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ListProfilesResponse struct {
	Profiles   []ProfileResponse `json:"profiles"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

func ToProfileResponse(profile *entity.UserProfile) ProfileResponse {
	resp := ProfileResponse{
		ID:          profile.ID,
		UserID:      profile.UserID,
		FirstName:   profile.FirstName,
		LastName:    profile.LastName,
		FullName:    profile.FullName(),
		Phone:       profile.Phone.String(),
		DateOfBirth: profile.DateOfBirth,
		AvatarURL:   profile.AvatarURL,
		Bio:         profile.Bio,
		CreatedAt:   profile.CreatedAt,
		UpdatedAt:   profile.UpdatedAt,
	}

	for _, addr := range profile.Addresses {
		resp.Addresses = append(resp.Addresses, ToAddressResponse(&addr))
	}

	return resp
}

func ToAddressResponse(address *entity.Address) AddressResponse {
	return AddressResponse{
		ID:        address.ID,
		UserID:    address.UserID,
		Street:    address.Street,
		City:      address.City,
		State:     address.State,
		ZipCode:   address.ZipCode,
		Country:   address.Country,
		IsDefault: address.IsDefault,
		CreatedAt: address.CreatedAt,
		UpdatedAt: address.UpdatedAt,
	}
}
