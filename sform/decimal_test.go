package sform

import (
	"strings"
	"testing"
)

func dec(t *testing.T, s string) Decimal {
	t.Helper()
	d, err := ParseDecimal(s)
	if err != nil {
		t.Fatalf("ParseDecimal(%q): %v", s, err)
	}
	return d
}

// REQ: CTL-001
func TestDecimalParseAndString(t *testing.T) {
	for in, want := range map[string]string{
		"0": "0", "19.99": "19.99", "19,99": "19.99", "-0,5": "-0.5", "1 234,50": "1234.50",
		"+7": "7", ".5": "0.5", "5.": "5", "0.001": "0.001", "-0.00": "0.00",
	} {
		if got := dec(t, in).String(); got != want {
			t.Errorf("ParseDecimal(%q) = %s, want %s", in, got, want)
		}
	}
	for _, in := range []string{"", "abc", "1.2.3", "1,2,3", "--1", "1e5", ".", "1" + strings.Repeat("0", MaxDigits), "0." + strings.Repeat("1", MaxDigits)} {
		if _, err := ParseDecimal(in); err != ErrBadDecimal {
			t.Errorf("ParseDecimal(%q): error %v, want ErrBadDecimal", in, err)
		}
	}
}

// REQ: CTL-001
func TestDecimalArithmetic(t *testing.T) {
	check := func(name string, got Decimal, want string) {
		t.Helper()
		if got.String() != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	check("0.1+0.2", dec(t, "0.1").Add(dec(t, "0.2")), "0.3")
	check("1.5-2.25", dec(t, "1.5").Sub(dec(t, "2.25")), "-0.75")
	check("2*1500.50", dec(t, "2").Mul(dec(t, "1500.50")), "3001.00")
	check("3001*23/100", dec(t, "3001.00").Mul(dec(t, "23")).Quo(dec(t, "100"), 2, HalfAway), "690.23")
	check("1/3", dec(t, "1").Quo(dec(t, "3"), 4, HalfAway), "0.3333")
	check("2/3", dec(t, "2").Quo(dec(t, "3"), 4, HalfAway), "0.6667")
	check("-2/3", dec(t, "-2").Quo(dec(t, "3"), 4, HalfAway), "-0.6667")
	check("round 1.005", dec(t, "1.005").Round(2, HalfAway), "1.01")
	check("round -1.005", dec(t, "-1.005").Round(2, HalfAway), "-1.01")
	check("round 1.004", dec(t, "1.004").Round(2, HalfAway), "1.00")
	check("round up 1.5", dec(t, "1.5").Round(3, HalfAway), "1.500")
	check("round 2.5 to 0", dec(t, "2.5").Round(0, HalfAway), "3")
	check("new", NewDecimal(1999, 2), "19.99")
	if dec(t, "1.5").Cmp(dec(t, "1.50")) != 0 || dec(t, "1.5").Cmp(dec(t, "1.49")) != 1 || dec(t, "-1").Cmp(Decimal{}) != -1 {
		t.Error("Cmp is wrong")
	}
	if got := dec(t, "0.25").Float64(); got != 0.25 {
		t.Errorf("Float64 = %v", got)
	}
	// A result longer than 18 digits loses the last decimal places, not the value.
	long := dec(t, "1.123456789").Mul(dec(t, "1.123456789")).Mul(dec(t, "1.123456789"))
	if long.Round(6, HalfAway).String() != "1.417977" {
		t.Errorf("long product = %s", long)
	}
}

// REQ: CTL-001
func TestDecimalTakesTheDigitsOfARule(t *testing.T) {
	// 10000000000 / 7 from goslogicgo: the old limit of 18 digits stopped the event.
	if got := dec(t, "10000000000").Quo(dec(t, "7"), 10, HalfAway).String(); got != "1428571428.5714285714" {
		t.Errorf("10000000000/7 = %s", got)
	}
	whole := strings.Repeat("9", MaxDigits)
	if got := dec(t, "-"+whole).String(); got != "-"+whole {
		t.Errorf("%d digits do not survive: %s", MaxDigits, got)
	}
	if got := dec(t, whole[:100]+","+whole[:100]).Scale(); got != 100 {
		t.Errorf("scale = %d", got)
	}
	big := NewDecimal(9_000_000_000_000_000, 0)
	if got := big.Mul(big).String(); got != "81"+strings.Repeat("0", 30) {
		t.Errorf("product = %s", got)
	}
	if got := uintDecimal(1<<64 - 1).String(); got != "18446744073709551615" {
		t.Errorf("uint64 = %s", got)
	}
}
