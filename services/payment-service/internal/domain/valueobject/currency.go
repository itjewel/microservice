package valueobject

import "errors"

var ErrInvalidCurrency = errors.New("invalid currency code")

type Currency struct {
	Code   string
	Symbol string
}

var supportedCurrencies = map[string]Currency{
	"USD": {Code: "USD", Symbol: "$"},
	"EUR": {Code: "EUR", Symbol: "€"},
	"GBP": {Code: "GBP", Symbol: "£"},
	"JPY": {Code: "JPY", Symbol: "¥"},
	"BDT": {Code: "BDT", Symbol: "৳"},
	"INR": {Code: "INR", Symbol: "₹"},
	"CAD": {Code: "CAD", Symbol: "C$"},
	"AUD": {Code: "AUD", Symbol: "A$"},
}

func NewCurrency(code string) (Currency, error) {
	currency, ok := supportedCurrencies[code]
	if !ok {
		return Currency{}, ErrInvalidCurrency
	}
	return currency, nil
}

func (c Currency) IsZero() bool {
	return c.Code == ""
}

func (c Currency) Equals(other Currency) bool {
	return c.Code == other.Code
}

func SupportedCurrencyCodes() []string {
	codes := make([]string, 0, len(supportedCurrencies))
	for code := range supportedCurrencies {
		codes = append(codes, code)
	}
	return codes
}
