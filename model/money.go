package model

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/shopspring/decimal"
)

// Money is an exact monetary amount. It keeps a decimal decimal representation
// in memory, serializes as an unquoted JSON number for API compatibility, and
// stores as a decimal string through database/sql. Ratios, multipliers and
// quota-per-unit constants stay float64; this type is only for money.
type Money struct {
	d decimal.Decimal
}

var zeroMoney = Money{d: decimal.Zero}

func MoneyFromDecimal(d decimal.Decimal) Money {
	if d.IsZero() {
		return zeroMoney
	}
	return Money{d: d}
}

func MoneyFromFloat(value float64) Money {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return zeroMoney
	}
	return MoneyFromDecimal(decimal.NewFromFloat(value))
}

// MulDecimal multiplies the amount by factor using exact decimal arithmetic.
// It exists so callers such as the automatic sale-markup path never have to
// round-trip through Float64(), which would silently drop precision on tiny
// prices (e.g. 0.00000001) and on repeated syncs.
func (m Money) MulDecimal(factor decimal.Decimal) Money {
	return MoneyFromDecimal(m.Decimal().Mul(factor))
}

func MoneyFromFloatPtr(value *float64) *Money {
	if value == nil {
		return nil
	}
	money := MoneyFromFloat(*value)
	return &money
}

func MoneyFromString(value string) (Money, error) {
	d, err := decimal.NewFromString(value)
	if err != nil {
		return zeroMoney, err
	}
	return MoneyFromDecimal(d), nil
}

// ParseMoneyStrict parses a non-negative money literal for new pricing, FX and
// invoice import paths. Unlike MoneyFromString it rejects empty input and
// negative values, and it never returns a usable zero on parse failure: the
// caller must handle the error. Refunds keep their own signed semantics and
// must NOT use this function (use MoneyFromString for signed amounts).
func ParseMoneyStrict(value string) (Money, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return zeroMoney, errors.New("money value is empty")
	}
	d, err := decimal.NewFromString(value)
	if err != nil {
		return zeroMoney, fmt.Errorf("invalid money value: %w", err)
	}
	if d.IsNegative() {
		return zeroMoney, errors.New("money value cannot be negative")
	}
	return MoneyFromDecimal(d), nil
}

func MustMoney(value string) Money {
	m, err := MoneyFromString(value)
	if err != nil {
		panic(fmt.Sprintf("invalid money literal %q: %v", value, err))
	}
	return m
}

func (m Money) Decimal() decimal.Decimal {
	if m.d.IsZero() {
		return decimal.Zero
	}
	return m.d
}

// Add/Sub use exact decimal arithmetic. They are the counterpart of MulDecimal
// so multi-dimensional price accumulation never round-trips through float64.
func (m Money) Add(other Money) Money {
	return MoneyFromDecimal(m.Decimal().Add(other.Decimal()))
}

func (m Money) Sub(other Money) Money {
	return MoneyFromDecimal(m.Decimal().Sub(other.Decimal()))
}

// DivDecimal divides by a non-zero decimal factor. A zero divisor is rejected
// instead of yielding an silently invalid result.
func (m Money) DivDecimal(divisor decimal.Decimal) (Money, error) {
	if divisor.IsZero() {
		return zeroMoney, errors.New("money divisor cannot be zero")
	}
	return MoneyFromDecimal(m.Decimal().Div(divisor)), nil
}

func (m Money) Float64() float64 {
	f, _ := m.Decimal().Float64()
	return f
}

func (m Money) String() string { return m.Decimal().String() }

func (m Money) IsZero() bool { return m.Decimal().IsZero() }

func (m Money) IsNegative() bool { return m.Decimal().IsNegative() }

func (m Money) Equal(other Money) bool { return m.Decimal().Equal(other.Decimal()) }

func (m Money) Value() (driver.Value, error) {
	return m.Decimal().Value()
}

func (m *Money) Scan(value interface{}) error {
	var d decimal.Decimal
	if err := d.Scan(value); err != nil {
		return err
	}
	m.d = d
	return nil
}

func (m Money) MarshalJSON() ([]byte, error) {
	return []byte(m.Decimal().String()), nil
}

func (m *Money) UnmarshalJSON(data []byte) error {
	return m.Scan(string(data))
}
