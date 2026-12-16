package sform

import (
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/polestorm/gosformgo/internal/mdedit"
)

// Drugi edytor pola z formatowaniem (ADR 0027): użytkownik pisze od razu w gotowym tekście, a źródło widzi na życzenie.
// Włącza go program przez App.RichText. Strona dostaje i odsyła dokument, zamiana na markdown jest tylko tutaj.

//go:embed assets/rich.css
var richCSS string

//go:embed assets/rich.js
var richJS string

//go:embed assets/richpaste.js
var richPasteJS string

// richMark poprzedza dokument przysłany ze strony; w polu ze źródłem taki znak nie występuje.
const richMark = "\x01"

func writesRich(r *renderer, n *Node) bool {
	rt, ok := r.st.(*Runtime)
	return ok && rt.RichText && rt.Markdown != nil && rt.opened(n) != "source"
}

// readRich zamienia przysłany dokument na markdown. Gdy nic się w nim nie zmieniło, oddaje tekst programu bez zmian.
func readRich(raw, was string) string {
	data, ok := strings.CutPrefix(raw, richMark)
	if !ok {
		return raw
	}
	doc, err := mdedit.Decode([]byte(data))
	if err != nil {
		return was
	}
	text := mdedit.Markdown(doc)
	if text == mdedit.Markdown(mdedit.Parse(was)) {
		return was
	}
	return text
}

func inputRich(r *renderer, ct control) {
	n, rt := ct.n, r.st.(*Runtime)
	doc := mdedit.Parse(ct.value)
	if doc == nil {
		doc = []mdedit.Block{}
	}
	data, _ := json.Marshal(doc)
	r.tag("div", with(r.common(ct), a("class", "sf-input sf-markdown sf-rich"), a("data-sf-rich", r.lit(n, "lines")), a("data-doc", string(data)),
		a("role", "textbox"), a("aria-multiline", "true"), a("tabindex", "0"), on("data-sf-kept", true),
		when(ct.aria == "", a("aria-labelledby", ct.id+"-label")), opt("data-placeholder", r.text(n, "placeholder")))...)
	// Fragmenty, których edytor nie zmienia, pokazuje konwerter programu. Definicje odnośników stoją zwykle osobno.
	for _, b := range doc {
		if b.Kind != mdedit.Raw {
			continue
		}
		out := string(rt.Markdown([]byte(b.Src)))
		r.tag("div", a("class", "sf-rich-raw"))
		if strings.TrimSpace(out) == "" {
			r.b.WriteString("<pre>")
			r.esc(b.Src)
			r.b.WriteString("</pre>")
		} else {
			r.b.WriteString(out)
		}
		r.end("div")
	}
	r.end("div")
}
