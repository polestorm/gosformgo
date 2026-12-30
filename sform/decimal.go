package sform

import (
	"errors"
	"math/big"
	"strings"

	"github.com/polestorm/godecimalgo/decimal"
)

// Decimal is an exact decimal number, meant for amounts, quantities and rates: 19.99 is stored as 1999 with
// two decimal places, so sums of money do not drift the way binary floating point does. The zero value is 0.
// It is the type of github.com/polestorm/godecimalgo/decimal, shared with the other go*go modules: addition,
// subtraction, multiplication and comparison are exact, and Quo and Round are told how many places to keep
// and how to round (HalfAway is the rounding of commercial arithmetic). Compare values with Equal or Cmp:
// the operator == does not compile on this type.
type Decimal = decimal.Decimal

// Rounding says what happens to the digits that Decimal.Quo and Decimal.Round drop.
type Rounding = decimal.Rounding

// The roundings of Decimal.Quo and Decimal.Round.
const (
	HalfAway = decimal.HalfAway // a half away from zero: 2.5 to 3, -2.5 to -3
	HalfEven = decimal.HalfEven // a half to the even digit: 2.5 to 2, 3.5 to 4
	Truncate = decimal.Truncate // the digits are dropped: 2.9 to 2
)

// ErrBadDecimal is returned by ParseDecimal for text that is not a decimal number.
var ErrBadDecimal = errors.New("sform.bad-decimal: not a decimal number")

// MaxDigits is the most digits a number read from text may have, before and after the point together. It is
// the limit of goslogicgo, so a field takes every number a rule computes.
const MaxDigits = 200

// NewDecimal returns coef divided by ten to the power of decimals: NewDecimal(1999, 2) is 19.99. It panics
// when decimals is negative.
func NewDecimal(coef int64, decimals int) Decimal { return decimal.New(coef, decimals) }

// ParseDecimal reads a number written with a decimal point or a decimal comma, such as "1 234,50" or
// "-0.5". Spaces used to group digits are ignored. A number of more than MaxDigits digits is an error.
func ParseDecimal(s string) (Decimal, error) {
	s = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\u00a0' || r == '\u202f' {
			return -1
		}
		return r
	}, s)
	s = strings.Replace(s, ",", ".", 1)
	// Length before reading: at most a sign, a point and MaxDigits digits.
	if len(s) > MaxDigits+2 || strings.Count(s, ".")+strings.Count(s, "-")+strings.Count(s, "+")+MaxDigits < len(s) {
		return Decimal{}, ErrBadDecimal
	}
	d, err := decimal.Parse(s)
	if err != nil {
		return Decimal{}, ErrBadDecimal
	}
	return d, nil
}

// maxPlaces limits the decimals attribute: more places than digits of the number make no sense.
const maxPlaces = MaxDigits

// uintDecimal converts an unsigned number, also one larger than int64.
func uintDecimal(u uint64) Decimal { return decimal.NewBig(new(big.Int).SetUint64(u), 0) }
