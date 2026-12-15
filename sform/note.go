package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strings"
)

//go:embed assets/note.css
var noteCSS string

// Note is the program side of <note>.
type Note struct {
	Text string
	Control
}

func init() {
	register("note", &element{
		// as="document": dłuższy tekst do czytania (instrukcja, licencja), z zachowanym podziałem na wiersze.
		attrs: attrs(stateAttrs, map[string]attrSpec{"as": enum("line", "document", "badge"), "tone": textRef}),
		text:  true, flow: true, leaf: true, css: noteCSS,
		goType: reflect.TypeFor[Note](),
		bind: func(field any) *binding {
			p := field.(*Note)
			return &binding{ctl: &p.Control, text: &p.Text}
		},
		init: func(b *binding, n *Node, s staticState) { *b.text = n.Text },
		check: func(p *parser, n *Node) {
			if v, ok := n.attrs["tone"]; ok && !v.Ref && !slices.Contains(tones, v.Raw) {
				p.fail(n.Line, CodeBadValue, "tone=%q: expected one of %s", v.Raw, strings.Join(tones, ", "))
			}
		},
		render: renderNote,
	})
}

// tones to nazwana lista znaczeń notatki i znaczka stanu.
var tones = []string{"neutral", "info", "success", "warning", "danger"}

func renderNote(r *renderer, n *Node, c ctx) {
	hidden := on("hidden", !r.st.boolProp(n, "visible", true))
	if r.lit(n, "as") == "document" {
		// tabindex: przewijane pole musi być osiągalne z klawiatury.
		r.tag("div", a("class", "sf-note sf-document"), a("data-sf-node", n.Key), a("tabindex", "0"), hidden)
		r.esc(dedent(r.st.content(n)))
		r.end("div")
		return
	}
	class := "sf-note"
	if r.lit(n, "as") == "badge" {
		class += " sf-badge"
	}
	// Znaczenie podaje program albo plik; kolor dla niego wybiera motyw. Nieznane znaczenie nic nie zmienia.
	if tone := r.text(n, "tone"); slices.Contains(tones, tone) {
		class += " sf-tone-" + tone
	}
	r.tag("p", a("class", class), a("data-sf-node", n.Key), hidden)
	r.esc(r.st.content(n))
	r.end("p")
}

// dedent zdejmuje wspólne wcięcie wierszy, które tekst dostał od wcięcia pliku formularza. Pierwszy wiersz
// nie ma wcięcia (treść elementu jest przycinana), więc się nie liczy.
func dedent(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	indent := -1
	for _, line := range lines[1:] {
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "" {
			continue
		}
		if n := len(line) - len(trimmed); indent < 0 || n < indent {
			indent = n
		}
	}
	for i, line := range lines {
		if i > 0 && indent > 0 && len(line) >= indent {
			line = line[indent:]
		}
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.Join(lines, "\n")
}
