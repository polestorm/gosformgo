// Package mdedit converts markdown into a document that can be edited on a page as formatted text, and back
// (ADR 0027). It does not know sform: a candidate for a separate library.
//
// The document is a flat list of blocks: paragraphs, headings and list items with an indentation level. What the
// editor cannot change (a table, a quote, a code block made only by indentation, HTML, a footnote) comes back as a
// Raw block with untouched source. A block nobody has changed also carries its source and goes back character for
// character.
package mdedit

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kinds of blocks.
const (
	Para    = "p"
	Bullet  = "ul"
	Ordered = "ol"
	Task    = "task"
	Fenced  = "code"  // a code block between ``` characters; text without emphasis
	Table   = "table" // a table pasted on the page; read from the source it is already a Raw block
	Raw     = "raw"   // headings are "h1" to "h6"
)

// Emphases of a piece of text; they can be combined.
const (
	Bold = 1 << iota
	Italic
	Strike
	Code
)

// Span is a piece of text with the same emphases. Link is the notation from the link's bracket, together with the
// title.
type Span struct {
	Text  string `json:"t"`
	Marks int    `json:"m,omitempty"`
	Link  string `json:"a,omitempty"`
}

// Block is a paragraph, a heading, a list item or an untouchable fragment. The character \n in the text is a line
// break.
type Block struct {
	Kind   string     `json:"k"`
	Depth  int        `json:"d,omitempty"` // list level, from 0
	Done   bool       `json:"x,omitempty"` // checked task
	Start  int        `json:"n,omitempty"` // first number of the list, when other than 1
	Loose  bool       `json:"l,omitempty"` // a loose list
	Marker string     `json:"c,omitempty"` // list marker
	Info   string     `json:"f,omitempty"` // info string of a code block, usually the language
	Spans  []Span     `json:"t,omitempty"`
	Rows   [][][]Span `json:"r,omitempty"` // table: rows, cells, pieces of text; the first row is the header

	// Origin: the number of the block in the source (from 1; 0: new), its notation and the gap after it. The page
	// clears Src when it changes the block.
	Index int    `json:"i,omitempty"`
	Src   string `json:"s,omitempty"`
	Gap   string `json:"g,omitempty"`
	Edge  int    `json:"e,omitempty"` // 1: first, 2: last item of its list in the source, 3: the only one
}

func (b Block) list() bool { return b.Kind == Bullet || b.Kind == Ordered || b.Kind == Task }

func (b Block) heading() int {
	if len(b.Kind) == 2 && b.Kind[0] == 'h' && b.Kind[1] >= '1' && b.Kind[1] <= '6' {
		return int(b.Kind[1] - '0')
	}
	return 0
}

// Text is the plain text of the block, without emphases.
func (b Block) Text() string {
	var s strings.Builder
	for _, sp := range b.Spans {
		s.WriteString(sp.Text)
	}
	return s.String()
}

var errDocument = errors.New("mdedit: not a document")

// Decode reads a document sent from the page.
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

// maxCells limits a table after its rows are padded to the longest; the page script keeps to a smaller number.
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

// clean removes control characters that markdown will not carry anyway.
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
