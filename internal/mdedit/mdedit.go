// Pakiet mdedit zamienia markdown na dokument, który można edytować na stronie jako sformatowany tekst, i z powrotem
// (ADR 0027). Nie zna sform: kandydat na osobną bibliotekę.
//
// Dokument to płaska lista bloków: akapity, nagłówki i punkty list z poziomem wcięcia. Czego edytor nie umie zmieniać
// (tabela, cytat, blok kodu z samego wcięcia, HTML, przypis), wraca jako blok Raw z nietkniętym źródłem. Blok, którego nikt nie zmienił,
// też niesie swoje źródło i trafia z powrotem co do znaku.
package mdedit

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Rodzaje bloków.
const (
	Para    = "p"
	Bullet  = "ul"
	Ordered = "ol"
	Task    = "task"
	Fenced  = "code"  // blok kodu między znakami ```; tekst bez wyróżnień
	Table   = "table" // tabela wklejona na stronie; odczytana ze źródła jest już blokiem Raw
	Raw     = "raw"   // nagłówki to "h1" do "h6"
)

// Wyróżnienia fragmentu tekstu; można je łączyć.
const (
	Bold = 1 << iota
	Italic
	Strike
	Code
)

// Span to fragment tekstu z tymi samymi wyróżnieniami. Link to zapis z nawiasu odnośnika, razem z tytułem.
type Span struct {
	Text  string `json:"t"`
	Marks int    `json:"m,omitempty"`
	Link  string `json:"a,omitempty"`
}

// Block to akapit, nagłówek, punkt listy albo nietykalny fragment. Znak \n w tekście to złamanie wiersza.
type Block struct {
	Kind   string     `json:"k"`
	Depth  int        `json:"d,omitempty"` // poziom listy, od 0
	Done   bool       `json:"x,omitempty"` // odhaczone zadanie
	Start  int        `json:"n,omitempty"` // pierwszy numer listy, gdy inny niż 1
	Loose  bool       `json:"l,omitempty"` // lista z odstępami
	Marker string     `json:"c,omitempty"` // znak listy
	Info   string     `json:"f,omitempty"` // opis bloku kodu, zwykle język
	Spans  []Span     `json:"t,omitempty"`
	Rows   [][][]Span `json:"r,omitempty"` // tabela: wiersze, komórki, fragmenty tekstu; pierwszy wiersz to nagłówek

	// Pochodzenie: numer bloku w źródle (od 1; 0: nowy), jego zapis i odstęp po nim. Strona czyści Src, gdy blok zmieni.
	Index int    `json:"i,omitempty"`
	Src   string `json:"s,omitempty"`
	Gap   string `json:"g,omitempty"`
	Edge  int    `json:"e,omitempty"` // 1: pierwszy, 2: ostatni punkt swojej listy w źródle, 3: jedyny
}

func (b Block) list() bool { return b.Kind == Bullet || b.Kind == Ordered || b.Kind == Task }

func (b Block) heading() int {
	if len(b.Kind) == 2 && b.Kind[0] == 'h' && b.Kind[1] >= '1' && b.Kind[1] <= '6' {
		return int(b.Kind[1] - '0')
	}
	return 0
}

// Text to sam tekst bloku, bez wyróżnień.
func (b Block) Text() string {
	var s strings.Builder
	for _, sp := range b.Spans {
		s.WriteString(sp.Text)
	}
	return s.String()
}

var errDocument = errors.New("mdedit: not a document")

// Decode czyta dokument przysłany ze strony.
func Decode(data []byte) ([]Block, error) {
	var doc []Block
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, errDocument
	}
	for i := range doc {
		b := &doc[i]
		if !(b.Kind == Para || b.Kind == Raw || b.Kind == Fenced || b.Kind == Table || b.list() || b.heading() > 0) || b.Depth < 0 || b.Start < 0 || b.Start > 999999999 || (b.Kind == Raw && b.Src == "") {
			return nil, errDocument
		}
		b.Depth = min(b.Depth, maxDepth)
		if strings.Trim(b.Gap, " \t\n") != "" || len(b.Marker) > 1 || !strings.Contains("-*+.)", b.Marker) {
			return nil, errDocument
		}
		if strings.ContainsFunc(b.Info, unicode.IsControl) {
			return nil, errDocument
		}
		if (b.Kind == Table) != (b.columns() > 0) || b.columns()*len(b.Rows) > maxCells {
			return nil, errDocument
		}
		if !b.checkSpans(b.Spans) {
			return nil, errDocument
		}
		for _, row := range b.Rows {
			for _, spans := range row {
				if !b.checkSpans(spans) {
					return nil, errDocument
				}
			}
		}
	}
	return doc, nil
}

// maxCells ogranicza tabelę po wyrównaniu wierszy do najdłuższego; skrypt strony trzyma się mniejszej liczby.
const maxCells = 100000

func (b Block) columns() int {
	n := 0
	for _, row := range b.Rows {
		n = max(n, len(row))
	}
	return n
}

func (b Block) checkSpans(spans []Span) bool {
	for j := range spans {
		sp := &spans[j]
		if strings.ContainsAny(sp.Link, "\r\n") {
			return false
		}
		sp.Marks &= Bold | Italic | Strike | Code
		if b.Kind == Fenced {
			sp.Marks, sp.Link = 0, ""
		}
		sp.Text = clean(sp.Text, b.Kind == Fenced)
	}
	return true
}

const maxDepth = 8

// clean usuwa znaki sterujące, których markdown i tak nie przeniesie.
func clean(s string, tabs bool) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "�")
	}
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t' && tabs:
			return r
		case r == '\t':
			return ' '
		case r < ' ' && r != '\n' || r == 0x7f:
			return -1
		}
		return r
	}, s)
}
