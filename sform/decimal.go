package sform

import (
	"errors"
	"math/big"
	"strings"
)

// Decimal is an exact decimal number, meant for amounts, quantities and rates: 19.99 is stored as 1999 with
// two decimal places, so sums of money do not drift the way binary floating point does. The zero value is 0.
// A Decimal holds up to 18 significant digits; a result that needs more is rounded in its last decimal
// places, and an operation whose whole part does not fit panics.
type Decimal struct {
	coef  int64
	scale uint8
}

// ErrBadDecimal is returned by ParseDecimal for text that is not a decimal number.
var ErrBadDecimal = errors.New("sform.bad-decimal: not a decimal number")

const maxScale = 18

// NewDecimal returns coef divided by ten to the power of decimals: NewDecimal(1999, 2) is 19.99.
func NewDecimal(coef int64, decimals int) Decimal {
	if decimals < 0 || decimals > maxScale {
		panic("sform: decimal places must be between 0 and 18")
	}
	return Decimal{coef, uint8(decimals)}
}

// ParseDecimal reads a number written with a decimal point or a decimal comma, such as "1 234,50" or
// "-0.5". Spaces used to group digits are ignored.
func ParseDecimal(s string) (Decimal, error) {
	s = strings.Map(func(r rune) rune {
		if r == ' ' || r == ' ' || r == ' ' {
			return -1
		}
		return r
	}, s)
	s = strings.Replace(s, ",", ".", 1)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(strings.TrimPrefix(s, "-"), "+")
	whole, frac, _ := strings.Cut(s, ".")
	digits := whole + frac
	if digits == "" || len(frac) > maxScale || strings.Trim(digits, "0123456789") != "" {
		return Decimal{}, ErrBadDecimal
	}
	c, _ := new(big.Int).SetString(digits, 10)
	if !c.IsInt64() {
		return Decimal{}, ErrBadDecimal
	}
	if neg {
		c.Neg(c)
	}
	return Decimal{c.Int64(), uint8(len(frac))}, nil
}

func pow10(n int) *big.Int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil) }

// roundQuo dzieli z zaokrągleniem połówek od zera (1,005 → 1,01; -1,005 → -1,01), jak w rachunkach.
func roundQuo(num, den *big.Int) *big.Int {
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	if r.Abs(r).Lsh(r, 1).CmpAbs(den) >= 0 {
		if (num.Sign() < 0) != (den.Sign() < 0) {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q
}

// fit wraca do 18 cyfr: obcina końcowe miejsca po przecinku, dopóki współczynnik się nie mieści.
func fit(c *big.Int, scale int) Decimal {
	for scale > 0 && (scale > maxScale || !c.IsInt64()) {
		c = roundQuo(c, big.NewInt(10))
		scale--
	}
	if !c.IsInt64() {
		panic("sform: decimal overflow")
	}
	return Decimal{c.Int64(), uint8(scale)}
}

// at zwraca współczynnik liczby przy podanej, nie mniejszej liczbie miejsc.
func (d Decimal) at(scale int) *big.Int {
	return new(big.Int).Mul(big.NewInt(d.coef), pow10(scale-int(d.scale)))
}

// Add returns d + e.
func (d Decimal) Add(e Decimal) Decimal {
	s := int(max(d.scale, e.scale))
	return fit(new(big.Int).Add(d.at(s), e.at(s)), s)
}

// Sub returns d - e.
func (d Decimal) Sub(e Decimal) Decimal { return d.Add(e.Neg()) }

// Neg returns -d.
func (d Decimal) Neg() Decimal { return fit(new(big.Int).Neg(big.NewInt(d.coef)), int(d.scale)) }

// Mul returns d × e with all the decimal places of the product; round the result with Round.
func (d Decimal) Mul(e Decimal) Decimal {
	return fit(new(big.Int).Mul(big.NewInt(d.coef), big.NewInt(e.coef)), int(d.scale)+int(e.scale))
}

// Quo returns d ÷ e rounded to the given number of decimal places. It panics when e is zero.
func (d Decimal) Quo(e Decimal, decimals int) Decimal {
	if e.coef == 0 {
		panic("sform: decimal division by zero")
	}
	if decimals < 0 || decimals > maxScale {
		panic("sform: decimal places must be between 0 and 18")
	}
	num := new(big.Int).Mul(big.NewInt(d.coef), pow10(int(e.scale)+decimals))
	den := new(big.Int).Mul(big.NewInt(e.coef), pow10(int(d.scale)))
	return fit(roundQuo(num, den), decimals)
}

// Round returns d with exactly the given number of decimal places; halves are rounded away from zero.
func (d Decimal) Round(decimals int) Decimal {
	if decimals < 0 || decimals > maxScale {
		panic("sform: decimal places must be between 0 and 18")
	}
	if decimals >= int(d.scale) {
		c := d.at(decimals)
		if !c.IsInt64() {
			return d // więcej miejsc się nie zmieści; wartość zostaje ta sama
		}
		return Decimal{c.Int64(), uint8(decimals)}
	}
	return fit(roundQuo(big.NewInt(d.coef), pow10(int(d.scale)-decimals)), decimals)
}

// Cmp compares the values: -1 when d < e, 0 when they are equal, +1 when d > e. 1.5 and 1.50 are equal.
func (d Decimal) Cmp(e Decimal) int {
	s := int(max(d.scale, e.scale))
	return d.at(s).Cmp(e.at(s))
}

// IsZero reports whether d is 0.
func (d Decimal) IsZero() bool { return d.coef == 0 }

// Sign returns -1, 0 or +1.
func (d Decimal) Sign() int { return big.NewInt(d.coef).Sign() }

// Float64 returns the nearest binary floating-point value, for charts and the like; do not compute money
// with it.
func (d Decimal) Float64() float64 {
	f, _ := new(big.Rat).SetFrac(big.NewInt(d.coef), pow10(int(d.scale))).Float64()
	return f
}

// String writes d with a decimal point and all its decimal places, for example "19.99" or "-0.500".
func (d Decimal) String() string {
	s := new(big.Int).Abs(big.NewInt(d.coef)).String()
	if n := int(d.scale); n > 0 {
		if len(s) <= n {
			s = strings.Repeat("0", n-len(s)+1) + s
		}
		s = s[:len(s)-n] + "." + s[len(s)-n:]
	}
	if d.coef < 0 {
		s = "-" + s
	}
	return s
}
