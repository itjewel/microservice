package entity

import "errors"

var (
	ErrFirstNameRequired = errors.New("first name is required")
	ErrLastNameRequired  = errors.New("last name is required")
	ErrUserNotFound      = errors.New("user profile not found")
	ErrAddressNotFound   = errors.New("address not found")
	ErrStreetRequired    = errors.New("street is required")
	ErrCityRequired      = errors.New("city is required")
	ErrCountryRequired   = errors.New("country is required")
)
