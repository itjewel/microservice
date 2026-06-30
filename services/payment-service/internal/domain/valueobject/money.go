package valueobject

import "errors"

var (
	ErrNegativeAmount    = errors.New("amount cannot be negative")
	ErrCurrencyMismatch  = errors.New("currency mismatch")
)

type Money struct {
	Amount   float64
	Currency Currency
}

func NewMoney(amount float64, currencyCode string) (Money, error) {
	if amount < 0 {
		return Money{}, ErrNegativeAmount
	}

	currency, err := NewCurrency(currencyCode)
	if err != nil {
		return Money{}, err
	}

	return Money{
		Amount:   amount,
		Currency: currency,
	}, nil
}

func (m Money) Add(other Money) (Money, error) {
	if !m.Currency.Equals(other.Currency) {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{
		Amount:   m.Amount + other.Amount,
		Currency: m.Currency,
	}, nil
}

func (m Money) Subtract(other Money) (Money, error) {
	if !m.Currency.Equals(other.Currency) {
		return Money{}, ErrCurrencyMismatch
	}
	result := m.Amount - other.Amount
	if result < 0 {
		return Money{}, ErrNegativeAmount
	}
	return Money{
		Amount:   result,
		Currency: m.Currency,
	}, nil
}

func (m Money) IsZero() bool {
	return m.Amount == 0
}

func (m Money) Equals(other Money) bool {
	return m.Amount == other.Amount && m.Currency.Equals(other.Currency)
}
