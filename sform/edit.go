package sform

import "reflect"

// Edit is the program side of <edit>.
type Edit struct {
	Value string
	Control
}

// Nazwane formaty (ADR 0004 pkt 21). Lista zamknięta; walidację robi program, nie formularz.
var formats = []string{"email", "iban", "nip", "pesel", "postal-code-pl", "regon"}

func init() {
	register("edit", &element{
		attrs: attrs(valueControl, map[string]attrSpec{
			"value": textRef, "placeholder": textRef, "maxlength": intLit, "lines": intLit,
			"format": enum(formats...), "mask": textLit, "secret": boolLit,
		}),
		flow: true, control: true, leaf: true,
		check: func(p *parser, n *Node) {
			p.positive(n, "lines", 0)
			p.positive(n, "maxlength", 0)
		},
		goType: reflect.TypeFor[Edit](),
		bind: func(field any) *binding {
			p := field.(*Edit)
			return &binding{ctl: &p.Control, text: &p.Value}
		},
		init:  initText,
		input: inputEdit,
		label: func(r *renderer, n *Node) (labelMode, bool) { return labelFor, multiline(r, n) },
	})
}

func multiline(r *renderer, n *Node) bool {
	lines := r.lit(n, "lines")
	return lines != "" && lines != "1"
}

func inputEdit(r *renderer, ct control) {
	n := ct.n
	at := with(r.common(ct), on("readonly", ct.readonly),
		opt("maxlength", r.lit(n, "maxlength")), opt("data-format", r.lit(n, "format")),
		opt("data-mask", r.lit(n, "mask")), opt("placeholder", r.text(n, "placeholder")))
	if multiline(r, n) {
		r.tag("textarea", with(at, a("class", "sf-input sf-text"), a("rows", r.lit(n, "lines")))...)
		r.esc(ct.value)
		r.end("textarea")
		return
	}
	typ, mode, pattern := "text", "", ""
	switch r.lit(n, "format") {
	case "email":
		typ = "email"
	case "nip":
		mode, pattern = "numeric", "[0-9]{10}"
	case "pesel":
		mode, pattern = "numeric", "[0-9]{11}"
	case "regon":
		mode, pattern = "numeric", "[0-9]{9}([0-9]{5})?"
	case "postal-code-pl":
		mode, pattern = "numeric", "[0-9]{2}-[0-9]{3}"
	}
	if r.lit(n, "secret") == "true" {
		// Hasło nie wraca na stronę: pole pokazuje tylko, że program jakąś wartość już ma. Puste pole
		// z takim znacznikiem nie jest przysyłane, więc sama podmiana elementu niczego nie kasuje.
		kept := ct.value != ""
		r.tag("input", with(at, a("type", "password"), a("class", "sf-input"), a("autocomplete", "off"),
			on("data-sf-kept", kept), when(kept, a("placeholder", "••••••••")))...)
		r.b.WriteString("\n")
		return
	}
	r.tag("input", with(at, a("type", typ), a("class", "sf-input"), opt("value", ct.value),
		opt("inputmode", mode), opt("pattern", pattern))...)
	r.b.WriteString("\n")
}
