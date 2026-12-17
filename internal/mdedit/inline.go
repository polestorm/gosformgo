package mdedit

import (
	"html"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// piece to fragment tekstu w trakcie czytania; ciąg gwiazdek, podkreśleń albo tyld ma delim.
type piece struct {
	text        string
	delim       byte
	size        int // długość ciągu na początku
	open, close bool
	marks       int
	link        string
	bracket     bool // nawias [, który może otwierać odnośnik
}

var entity = regexp.MustCompile(`^&(?:#[0-9]{1,7}|#[xX][0-9a-fA-F]{1,6}|[a-zA-Z][a-zA-Z0-9]{1,31});`)

// mailLink: adres poczty w nawiasach ostrych nie musi zaczynać się literą.
var mailLink = regexp.MustCompile("^<[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@")

// oldCode: kody 128–159 pakiet html czyta jak przeglądarka, według strony kodowej Windows, a CommonMark jako znaki
// sterujące. Takiego akapitu edytor nie rusza.
var oldCode = regexp.MustCompile(`^&#(?:0*1(?:2[89]|[345][0-9])|[xX]0*[89][0-9a-fA-F]);`)

// isSpace to odstęp w rozumieniu CommonMark. unicode.IsSpace liczy też U+2028, U+2029 i U+0085, przy których znak
// wyróżnienia zachowuje się jak przy literze.
func isSpace(r rune) bool { return unicode.Is(unicode.Zs, r) || strings.ContainsRune("\t\n\f\r", r) }

func isPunct(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) }
func asciiPunct(c byte) bool {
	return c > ' ' && c < 0x7f && !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z')
}

// longText: dłuższy akapit zostaje nietknięty, bo czas czytania rośnie z kwadratem długości.
const longText = 20000

func readInline(s string, refs bool) ([]Span, bool) {
	if len(s) > longText {
		return nil, false
	}
	return parseInline(s, refs)
}

// parseInline czyta tekst akapitu według reguł CommonMark i GFM. ok mówi, czy edytor umie oddać wszystko, co w nim jest;
// refs: dokument ma definicje odnośników, więc sam nawias kwadratowy też może być odnośnikiem.
func parseInline(s string, refs bool) (spans []Span, ok bool) {
	var ps []piece
	var brackets []int
	text := func(t string, marks int) {
		if n := len(ps); n > 0 && ps[n-1].delim == 0 && !ps[n-1].bracket && ps[n-1].marks == marks && marks == 0 {
			ps[n-1].text += t
			return
		}
		ps = append(ps, piece{text: t, marks: marks})
	}
	for i := 0; i < len(s); {
		switch c := s[i]; c {
		case '\\':
			switch {
			case i+1 < len(s) && s[i+1] == '\n':
				text("\n", 0)
				i += 2
				for i < len(s) && s[i] == ' ' {
					i++
				}
			case i+1 < len(s) && asciiPunct(s[i+1]):
				text(s[i+1:i+2], 0)
				i += 2
			default:
				text(`\`, 0)
				i++
			}
		case '\n':
			// Dwie spacje na końcu wiersza łamią wiersz, zwykły koniec wiersza to odstęp. Liczą się spacje w źródle, nie
			// odstępy zapisane kodem („&#32;”).
			br := strings.HasSuffix(s[:i], "  ")
			if n := len(ps); n > 0 && ps[n-1].delim == 0 && ps[n-1].marks == 0 && !ps[n-1].bracket {
				ps[n-1].text = strings.TrimRight(ps[n-1].text, " ")
			}
			i++
			for i < len(s) && s[i] == ' ' {
				i++
			}
			if br {
				text("\n", 0)
			} else {
				text(" ", 0)
			}
		case '`':
			n := runLen(s, i)
			end := -1
			for j := i + n; j < len(s); {
				if s[j] != '`' {
					j++
					continue
				}
				m := runLen(s, j)
				if m == n {
					end = j
					break
				}
				j += m
			}
			if end < 0 {
				text(s[i:i+n], 0)
				i += n
				continue
			}
			code := strings.ReplaceAll(s[i+n:end], "\n", " ")
			if len(code) > 2 && code[0] == ' ' && code[len(code)-1] == ' ' && strings.Trim(code, " ") != "" {
				code = code[1 : len(code)-1]
			}
			text(code, Code)
			i = end + n
		case '&':
			if m := entity.FindString(s[i:]); m != "" {
				if oldCode.MatchString(m) {
					return nil, false
				}
				// Dawne nazwy bez średnika („&nbsp0;”) pakiet html czyta po kawałku; w CommonMark to zwykły tekst.
				if u := html.UnescapeString(m); u != m && (u == ";" || !strings.HasSuffix(u, ";")) {
					text(strings.ReplaceAll(u, "\n", " "), 0)
					i += len(m)
					continue
				}
			}
			text("&", 0)
			i++
		case '<':
			if i+1 < len(s) && (s[i+1] == '/' || s[i+1] == '!' || s[i+1] == '?' || unicode.IsLetter(rune(s[i+1]))) || mailLink.MatchString(s[i:]) {
				return nil, false // znacznik HTML albo adres w nawiasach ostrych
			}
			text("<", 0)
			i++
		case '!':
			if strings.HasPrefix(s[i:], "![") {
				return nil, false
			}
			text("!", 0)
			i++
		case '[':
			if strings.HasPrefix(s[i:], "[^") || strings.HasPrefix(s[i:], "[[") {
				return nil, false
			}
			brackets = append(brackets, len(ps))
			ps = append(ps, piece{text: "[", bracket: true})
			i++
		case ']':
			i++
			if len(brackets) == 0 {
				text("]", 0)
				continue
			}
			open := brackets[len(brackets)-1]
			brackets = brackets[:len(brackets)-1]
			dest, n := linkTail(s[i:])
			if n == 0 {
				if refs || strings.HasPrefix(s[i:], "(") {
					return nil, false // odnośnik z definicji albo z adresem w zapisie, którego tu nie czytamy
				}
				text("]", 0)
				continue
			}
			emphasis(ps[open+1:])
			ps[open].text, ps[open].bracket = "", false
			shown := ""
			for j := open + 1; j < len(ps); j++ {
				ps[j].link = dest
				ps[j].open, ps[j].close = false, false // co zostało bez pary, jest w odnośniku zwykłym tekstem
				shown += ps[j].text
			}
			if strings.TrimSpace(shown) == "" {
				return nil, false // odnośnik bez tekstu: edytor nie miałby czego pokazać
			}
			ps = append(ps, piece{marks: Code << 1}) // granica: tekst po odnośniku nie dokleja się do niego
			brackets = nil                           // odnośnik nie może stać w odnośniku
			i += n
		case '*', '_', '~':
			n := runLen(s, i)
			before, _ := utf8.DecodeLastRuneInString(s[:i])
			after, _ := utf8.DecodeRuneInString(s[i+n:])
			if i == 0 {
				before = ' '
			}
			if i+n == len(s) {
				after = ' '
			}
			left := !isSpace(after) && (!isPunct(after) || isSpace(before) || isPunct(before))
			right := !isSpace(before) && (!isPunct(before) || isSpace(after) || isPunct(after))
			p := piece{text: s[i : i+n], delim: c, size: n, open: left, close: right}
			if c == '_' {
				p.open, p.close = left && (!right || isPunct(before)), right && (!left || isPunct(after))
			}
			if c == '~' && n != 2 { // jedna tylda bywa przekreśleniem tylko u niektórych
				p.delim = 0
			}
			ps = append(ps, p)
			i += n
		default:
			j := i + 1
			for j < len(s) && !strings.ContainsRune("\\\n`&<![]*_~", rune(s[j])) {
				j++
			}
			text(s[i:j], 0)
			i = j
		}
	}
	emphasis(ps)
	for _, p := range ps {
		spans = appendSpan(spans, Span{p.text, p.marks & (Bold | Italic | Strike | Code), p.link})
	}
	return spans, true
}

func runLen(s string, i int) int {
	n := 1
	for i+n < len(s) && s[i+n] == s[i] {
		n++
	}
	return n
}

func appendSpan(spans []Span, sp Span) []Span {
	if sp.Text == "" {
		return spans
	}
	if n := len(spans); n > 0 && spans[n-1].Marks == sp.Marks && spans[n-1].Link == sp.Link {
		spans[n-1].Text += sp.Text
		return spans
	}
	return append(spans, sp)
}

// emphasis łączy ciągi znaczników w pary („process emphasis” z CommonMark) i nadaje wyróżnienia temu, co między nimi.
func emphasis(ps []piece) {
	for c := 0; c < len(ps); c++ {
		closer := &ps[c]
		for closer.delim != 0 && closer.close && closer.text != "" {
			found := false
			for o := c - 1; o >= 0; o-- {
				opener := &ps[o]
				if opener.delim != closer.delim || !opener.open || opener.text == "" {
					continue
				}
				if closer.delim == '~' {
					if len(opener.text) != len(closer.text) {
						continue
					}
				} else if (opener.close || closer.open) && (opener.size+closer.size)%3 == 0 && (opener.size%3 != 0 || closer.size%3 != 0) {
					continue
				}
				use, mark := 1, Italic
				if closer.delim == '~' {
					use, mark = len(closer.text), Strike
				} else if len(opener.text) >= 2 && len(closer.text) >= 2 {
					use, mark = 2, Bold
				}
				for k := o + 1; k < c; k++ {
					ps[k].marks |= mark
					if ps[k].delim != 0 { // niesparowane znaczniki w środku są już tekstem
						ps[k].open, ps[k].close = false, false
					}
				}
				// Reszta ciągu otwierającego stoi przed wyróżnieniem, a zamykającego za nim.
				opener.text, closer.text = opener.text[use:], closer.text[use:]
				found = true
				break
			}
			if !found {
				break
			}
		}
	}
}

var linkPattern = regexp.MustCompile(`^\([ \n]*((?:<[^<>\\\n]*>|[^\s()<>\\][^\s()\\]*(?:\([^\s()\\]*\)[^\s()\\]*)*)(?:[ \n]+(?:"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'))?)[ \n]*\)`)

// linkTail czyta nawias z adresem po ]; oddaje jego treść bez zmian i długość całości.
func linkTail(s string) (dest string, n int) {
	m := linkPattern.FindStringSubmatch(s)
	if m == nil || m[1] == "" || strings.Contains(m[1], "\n") {
		return "", 0
	}
	return m[1], len(m[0])
}
