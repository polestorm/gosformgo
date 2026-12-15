package sform

import (
	"strings"
	"time"
	"unicode"
)

// Nazwane formaty pola tekstowego (ADR 0004 pkt 21, ADR 0019). Użytkownik pisze, jak mu wygodnie; program
// dostaje czysty zapis, a pole pokazuje go czytelnie. Wartości, której nie da się odczytać, nie ruszamy.
type textFormat struct {
	clean func(raw string) string   // usuwa to, co tylko dzieli zapis
	valid func(value string) bool   // sprawdza czysty zapis
	show  func(value string) string // zapis w polu; nil: taki sam
	typ   string                    // rodzaj pola w przeglądarce
	mode  string                    // klawiatura na ekranie dotykowym
}

var formats = map[string]textFormat{
	"email":          {clean: strings.TrimSpace, valid: validEmail, typ: "email"},
	"iban":           {clean: func(s string) string { return strings.ToUpper(compact(s, "")) }, valid: validIBAN, show: func(s string) string { return grouped(s, 4) }},
	"nip":            {clean: func(s string) string { return strings.TrimPrefix(strings.ToUpper(compact(s, "")), "PL") }, valid: validNIP, mode: "numeric"},
	"pesel":          {clean: func(s string) string { return compact(s, "") }, valid: validPESEL, mode: "numeric"},
	"phone":          {clean: func(s string) string { return compact(s, "()") }, valid: validPhone, show: showPhone, typ: "tel"},
	"postal-code-pl": {clean: cleanPostalCode, valid: validPostalCode, mode: "numeric"},
	"regon":          {clean: func(s string) string { return compact(s, "") }, valid: validREGON, mode: "numeric"},
}

// tidyFormat zamienia wpis na czysty zapis; gdy się nie da, wpis zostaje taki, jaki jest.
func tidyFormat(name, raw string) string {
	if f, ok := formats[name]; ok {
		if v := f.clean(raw); v == "" || f.valid(v) {
			return v
		}
	}
	return raw
}

func showFormat(name, value string) string {
	if f, ok := formats[name]; ok && f.show != nil && f.valid(value) {
		return f.show(value)
	}
	return value
}

// compact usuwa odstępy i kreski każdego rodzaju oraz podane znaki.
func compact(s, also string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Pd, r) || r == '​' || r == '−' || strings.ContainsRune(also, r) {
			return -1
		}
		return r
	}, s)
}

func grouped(s string, n int) string {
	var b strings.Builder
	for i, r := range s {
		if i > 0 && i%n == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func digits(s string, length int) bool {
	return len(s) == length && strings.Trim(s, "0123456789") == ""
}

// weighted to suma cyfr pomnożonych przez wagi.
func weighted(s string, weights ...int) int {
	sum := 0
	for i, w := range weights {
		sum += w * int(s[i]-'0')
	}
	return sum
}

func validNIP(s string) bool {
	return digits(s, 10) && strings.Trim(s, "0") != "" && weighted(s, 6, 5, 7, 2, 3, 4, 5, 6, 7)%11 == int(s[9]-'0')
}

// validPESEL sprawdza cyfrę kontrolną i datę urodzenia; stulecie jest zapisane w miesiącu.
func validPESEL(s string) bool {
	if !digits(s, 11) || weighted(s, 1, 3, 7, 9, 1, 3, 7, 9, 1, 3, 1)%10 != 0 {
		return false
	}
	month := weighted(s[2:4], 10, 1)
	year := [...]int{1900, 2000, 2100, 2200, 1800}[month/20] + weighted(s, 10, 1)
	month, day := month%20, weighted(s[4:6], 10, 1)
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return month >= 1 && month <= 12 && day >= 1 && t.Day() == day
}

func validREGON(s string) bool {
	if digits(s, 14) {
		return validREGON(s[:9]) && weighted(s, 2, 4, 8, 5, 0, 9, 7, 3, 6, 1, 2, 4, 8)%11%10 == int(s[13]-'0')
	}
	return digits(s, 9) && strings.Trim(s, "0") != "" && weighted(s, 8, 9, 2, 3, 4, 5, 6, 7)%11%10 == int(s[8]-'0')
}

// validIBAN liczy resztę z dzielenia przez 97 (ISO 13616); długość sprawdza dla polskich numerów.
func validIBAN(s string) bool {
	if len(s) < 15 || len(s) > 34 || !digits(s[2:4], 2) || s[:2] == "PL" && len(s) != 28 {
		return false
	}
	rest := 0
	for i := range len(s) {
		switch c := s[(i+4)%len(s)]; {
		case c >= '0' && c <= '9':
			rest = (rest*10 + int(c-'0')) % 97
		case c >= 'A' && c <= 'Z':
			rest = (rest*100 + int(c-'A') + 10) % 97
		default:
			return false
		}
	}
	return rest == 1 && s[0] >= 'A' && s[1] >= 'A'
}

func cleanPostalCode(raw string) string {
	s := compact(raw, "")
	if digits(s, 5) {
		return s[:2] + "-" + s[2:]
	}
	return s
}

func validPostalCode(s string) bool {
	return len(s) == 6 && s[2] == '-' && digits(s[:2]+s[3:], 5)
}

// validPhone: cyfry, opcjonalnie z plusem i numerem kraju; najwyżej 15 cyfr, jak w E.164.
func validPhone(s string) bool {
	n := strings.TrimPrefix(s, "+")
	return len(n) >= 7 && len(n) <= 15 && digits(n, len(n))
}

// showPhone dzieli numer na trójki; numer kraju oddziela tylko tam, gdzie wiadomo, ile ma cyfr.
func showPhone(s string) string {
	switch n := strings.TrimPrefix(s, "+"); {
	case n == s:
		return grouped(n, 3)
	case strings.HasPrefix(n, "48") && len(n) == 11:
		return "+48 " + grouped(n[2:], 3)
	}
	return s
}

// validEmail sprawdza budowę adresu, a nie to, czy skrzynka istnieje.
func validEmail(s string) bool {
	local, domain, ok := strings.Cut(s, "@")
	if !ok || local == "" || len(local) > 64 || len(s) > 254 || strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(`"(),:;<>[\]`, r)
	}) || strings.Contains(domain, "@") || strings.HasPrefix(local, ".") || strings.HasSuffix(local, ".") || strings.Contains(local, "..") {
		return false
	}
	labels := strings.Split(domain, ".")
	for _, l := range labels {
		if l == "" || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return false
		}
	}
	return len(labels) > 1
}
