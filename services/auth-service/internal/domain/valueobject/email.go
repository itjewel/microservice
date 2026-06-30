package valueobject

import (
	"errors"
	"net/mail"
	"strings"
)

var (
	ErrInvalidEmail = errors.New("invalid email address")
	ErrEmptyEmail   = errors.New("email address cannot be empty")
)

type Email struct {
	address string
}

func NewEmail(address string) (*Email, error) {
	address = strings.TrimSpace(strings.ToLower(address))
	if address == "" {
		return nil, ErrEmptyEmail
	}

	if _, err := mail.ParseAddress(address); err != nil {
		return nil, ErrInvalidEmail
	}

	return &Email{address: address}, nil
}

func (e *Email) String() string {
	return e.address
}

func (e *Email) Equals(other *Email) bool {
	return e.address == other.address
}

func (e *Email) Domain() string {
	parts := strings.Split(e.address, "@")
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}
