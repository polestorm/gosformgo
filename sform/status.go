package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strings"
)

// Element <status>: pasek stanu na dole okna, jak TStatusBar w Delphi (ADR 0039). Stoi na samym końcu
// formularza (grupa @bottom w rejestrze). Domyślnie stoi pod treścią, a przy długiej treści trzyma się dołu okna;
// anchor="window" (opt-in) mówi, że pasek należy do okna, więc stoi na jego dole także pod krótką treścią. W nim pola <cell>: pierwsze
// zajmuje resztę miejsca, pozostałe tyle, ile potrzebują. Tekst i znaczenie pola ustawia program.

//go:embed assets/status.css
var statusCSS string

// StatusCell is the program side of a named <cell> in the status bar. Tone is one of the meanings a <note>
// has (neutral, info, success, warning, danger); empty or unknown means neutral.
type StatusCell struct {
	Control
	Text string
	Tone string
}

func init() {
	register("status", &element{
		category: "window",
		doc:      "The status bar at the bottom of the window, with cells the program fills.",
		docs: map[string]string{
			"anchor":        "What the bar belongs to.",
			"anchor=window": "The window: the bar stands at its bottom even under short content. Without it the bar follows the content and keeps to the bottom only when the content is long.",
		},
		attrs:    map[string]attrSpec{"caption": textLit, "anchor": enum("window")},
		children: []string{"cell"},
		bottom:   true, leaf: true, container: true,
		check: func(p *parser, n *Node) {
			if len(n.Children) == 0 {
				p.fail(n.Line, CodeMissingAttribute, "<status> needs at least one <cell>")
			}
		},
		render: renderStatus, drawText: textStatus, css: statusCSS,
	})
	register("cell", &element{
		doc: "A cell of the status bar; the first takes the rest of the room, the others what they need.",
		docs: map[string]string{
			"text": "The text of the cell when the form opens; the program changes it.",
			"tone": "The meaning of the text; the theme gives the colour.",
		},
		ownEventsOnly: true,
		attrs:         attrs(stateAttrs, map[string]attrSpec{"text": textLit, "tone": enum(tones...)}),
		check: func(p *parser, n *Node) {
			_, named := n.attrs["name"]
			if _, text := n.attrs["text"]; !named && !text {
				p.fail(n.Line, CodeMissingAttribute, "<cell> needs a name (the program fills it in) or a text")
			}
		},
		goType: reflect.TypeFor[StatusCell](),
		bind: func(field any) *binding {
			c := field.(*StatusCell)
			return &binding{ctl: &c.Control, text: &c.Text, ext: c}
		},
		init: func(b *binding, n *Node, s staticState) {
			*b.text = n.attrs["text"].Raw
			b.ext.(*StatusCell).Tone = n.attrs["tone"].Raw
		},
		setAttr: func(b *binding, attr, raw string) {
			switch attr {
			case "text":
				*b.text = raw
			case "tone":
				b.ext.(*StatusCell).Tone = raw
			}
		},
		getAttr: func(b *binding, attr string) (string, bool) {
			switch attr {
			case "text":
				return *b.text, true
			case "tone":
				return b.ext.(*StatusCell).Tone, true
			}
			return "", false
		},
	})
}

// cellState: tekst i znaczenie pola; w oknie od programu, bez programu z pliku.
func cellState(st state, n *Node) (text, tone string) {
	if rt, ok := st.(*Runtime); ok {
		if b := rt.bound[n.Key]; b != nil {
			return *b.text, b.ext.(*StatusCell).Tone
		}
	}
	return n.attrs["text"].Raw, n.attrs["tone"].Raw
}

func renderStatus(r *renderer, n *Node, c ctx) {
	label := r.lit(n, "caption")
	if label == "" {
		label = r.message("status")
	}
	// role="status": czytnik ekranu odczytuje zmianę bez przenoszenia kursora.
	r.tag("footer", a("class", "sf-status-bar"), a("data-sf-node", n.Key), a("role", "status"), a("aria-label", label),
		opt("data-sf-anchor", r.lit(n, "anchor")))
	for _, ch := range n.Children {
		text, tone := cellState(r.st, ch)
		class := "sf-status-cell"
		if slices.Contains(tones, tone) && tone != "neutral" {
			class += " sf-tone-" + tone
		}
		r.tag("span", a("class", class), a("data-sf-node", ch.Key), on("hidden", !r.st.boolProp(ch, "visible", true)))
		r.esc(text)
		r.end("span")
	}
	r.end("footer")
}

// textStatus: kreska i pola rozdzielone pionową kreską, w jednym wierszu ucinanym do szerokości.
func textStatus(t *texter, n *Node, w int, c textCtx) block {
	var parts []string
	for _, ch := range n.Children {
		if !t.st.boolProp(ch, "visible", true) {
			continue
		}
		text, tone := cellState(t.st, ch)
		switch tone {
		case "danger":
			text = t.paint(styleDanger, text)
		case "warning", "info", "success":
			text = t.paint(styleStrong, text)
		}
		parts = append(parts, text)
	}
	return block{strings.Repeat(t.g.h, w), t.cut(strings.Join(parts, " "+t.g.v+" "), w)}
}
