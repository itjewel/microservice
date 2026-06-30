package valueobject

import (
	"database/sql/driver"
	"errors"
	"regexp"
)

var phoneRegex = regexp.MustCompile(`^\+?[1-9]\d{6,14}$`)

var ErrInvalidPhone = errors.New("invalid phone number format")

type Phone string

func NewPhone(number string) (Phone, error) {
	if number == "" {
		return Phone(""), nil
	}
	if !phoneRegex.MatchString(number) {
		return "", ErrInvalidPhone
	}
	return Phone(number), nil
}

func (p Phone) String() string {
	return string(p)
}

func (p Phone) Value() (driver.Value, error) {
	return string(p), nil
}

func (p *Phone) Scan(value interface{}) error {
	if value == nil {
		*p = ""
		return nil
	}
	switch v := value.(type) {
	case string:
		*p = Phone(v)
		return nil
	case []byte:
		*p = Phone(string(v))
		return nil
	default:
		return errors.New("unsupported type for Phone")
	}
}
