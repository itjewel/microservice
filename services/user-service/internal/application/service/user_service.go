package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/microservice-project/user-service/internal/application/dto"
	"github.com/microservice-project/user-service/internal/domain/entity"
	"github.com/microservice-project/user-service/internal/domain/repository"
	"github.com/microservice-project/user-service/internal/domain/valueobject"
)

type UserService struct {
	userRepo    repository.UserRepository
	addressRepo repository.AddressRepository
}

func NewUserService(userRepo repository.UserRepository, addressRepo repository.AddressRepository) *UserService {
	return &UserService{
		userRepo:    userRepo,
		addressRepo: addressRepo,
	}
}

func (s *UserService) GetProfile(ctx context.Context, userID uuid.UUID) (*dto.ProfileResponse, error) {
	profile, err := s.userRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	resp := dto.ToProfileResponse(profile)
	return &resp, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error) {
	profile, err := s.userRepo.GetByUserID(ctx, userID)
	if err != nil {
		if err == entity.ErrUserNotFound {
			profile, err = entity.NewUserProfile(userID, req.FirstName, req.LastName)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	profile.FirstName = req.FirstName
	profile.LastName = req.LastName
	profile.AvatarURL = req.AvatarURL
	profile.Bio = req.Bio

	if req.Phone != "" {
		phone, err := valueobject.NewPhone(req.Phone)
		if err != nil {
			return nil, err
		}
		profile.Phone = phone
	}

	if req.DateOfBirth != "" {
		dob, err := time.Parse("2006-01-02", req.DateOfBirth)
		if err != nil {
			return nil, err
		}
		profile.DateOfBirth = &dob
	}

	existing, _ := s.userRepo.GetByUserID(ctx, userID)
	if existing == nil {
		err = s.userRepo.Create(ctx, profile)
	} else {
		profile.ID = existing.ID
		err = s.userRepo.Update(ctx, profile)
	}
	if err != nil {
		return nil, err
	}

	resp := dto.ToProfileResponse(profile)
	return &resp, nil
}

func (s *UserService) DeleteProfile(ctx context.Context, userID uuid.UUID) error {
	profile, err := s.userRepo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}
	return s.userRepo.Delete(ctx, profile.ID)
}

func (s *UserService) ListProfiles(ctx context.Context, page, pageSize int) (*dto.ListProfilesResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	profiles, total, err := s.userRepo.List(ctx, offset, pageSize)
	if err != nil {
		return nil, err
	}

	var profileResponses []dto.ProfileResponse
	for _, p := range profiles {
		profileResponses = append(profileResponses, dto.ToProfileResponse(&p))
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &dto.ListProfilesResponse{
		Profiles:   profileResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *UserService) AddAddress(ctx context.Context, userID uuid.UUID, req dto.CreateAddressRequest) (*dto.AddressResponse, error) {
	_, err := s.userRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	address, err := entity.NewAddress(userID, req.Street, req.City, req.State, req.ZipCode, req.Country, req.IsDefault)
	if err != nil {
		return nil, err
	}

	if req.IsDefault {
		_ = s.addressRepo.SetDefault(ctx, userID, address.ID)
	}

	if err := s.addressRepo.Create(ctx, address); err != nil {
		return nil, err
	}

	resp := dto.ToAddressResponse(address)
	return &resp, nil
}

func (s *UserService) GetAddresses(ctx context.Context, userID uuid.UUID) ([]dto.AddressResponse, error) {
	addresses, err := s.addressRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var responses []dto.AddressResponse
	for _, addr := range addresses {
		responses = append(responses, dto.ToAddressResponse(&addr))
	}
	return responses, nil
}
