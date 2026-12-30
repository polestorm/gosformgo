package sform

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"unicode/utf16"
)

// Edit is the program side of <edit>. With a format, Value is the plain form of what the user typed, such as
// 5260250274 for "526-025-02-74" and +48601234567 for "+48 601 234 567"; text that does not fit the format
// stays as typed, with a message next to the field. With format="markdown" Value is the Markdown source.
type Edit struct {
	Value string
	Control
}

func init() {
	register("edit", &element{
		category: "fields",
		doc:      "A text field: one line, or several with lines.",
		docs: map[string]string{
			"value":                 "The text the field has when the form opens.",
			"format":                "The kind of text the field expects; the library checks it and writes it the usual way.",
			"format=email":          "An e-mail address.",
			"format=iban":           "A bank account number in the IBAN form.",
			"format=nip":            "A Polish tax identification number (NIP).",
			"format=pesel":          "A Polish personal identification number (PESEL).",
			"format=phone":          "A telephone number.",
			"format=postal-code-pl": "A Polish postal code, 00-000.",
			"format=regon":          "A Polish business register number (REGON).",
			"format=markdown":       "Formatted text written in Markdown, with a toolbar; needs lines.",
			"lines":                 "The number of lines the field shows; more than one makes a field for longer text.",
			"secret":                "Whether the text is hidden as it is typed, for passwords.",
		},
		asserts: []AssertInfo{
			{Test: `not(string(@format) = 'markdown' and (not(@lines) or string(@lines) = '1' or string(@secret) = 'true'))`, Code: CodeConflict, Message: `format="markdown" needs a field with "lines" greater than 1, and not a secret one`},
		},
		attrs: attrs(valueControl, map[string]attrSpec{
			"value": textRef, "placeholder": textRef, "maxlength": intLit, "lines": intUpTo(maxLines),
			"format": enum(append(slices.Sorted(maps.Keys(formats)), "markdown")...), "mask": textLit, "secret": boolLit, "spelling": boolLit,
			"tools": toolsAttr,
		}),
		flow: true, control: true, leaf: true,
		check: func(p *parser, n *Node) {
			p.positive(n, "lines", 0)
			p.positive(n, "maxlength", 0)
			if isMarkdown(n) && (!manyLines(n) || n.attrs["secret"].Raw == "true") {
				p.fail(n.Line, CodeConflict, `format="markdown" needs a field with "lines" greater than 1, and not a secret one`)
			}
		},
		css: markdownCSS + richCSS + toolsCSS, js: markdownJS + richPasteJS + richJS + toolsJS,
		// The preview of markdown text is turned on by the user; the instance remembers it, like an open tab.
		opens: func(n *Node, value string) bool {
			return isMarkdown(n) && (value == "preview" || value == "source" || value == "write")
		},
		event:  func(rt *Runtime, n *Node, _ *binding, arg string) { rt.setOpened(n, arg) }, // the program draws the preview
		goType: reflect.TypeFor[Edit](),
		bind: func(field any) *binding {
			p := field.(*Edit)
			get := func(n *Node, loc locale) string { return showFormat(n.attrs["format"].Raw, p.Value) }
			set := func(n *Node, raw string, loc locale) (changed, redraw bool) {
				if raw == get(n, loc) {
					return false, false
				}
				was := p.Value
				if isMarkdown(n) {
					p.Value = readRich(raw, was)
					return p.Value != was, false
				}
				p.Value = tidyFormat(n.attrs["format"].Raw, raw)
				return p.Value != was, get(n, loc) != raw
			}
			return &binding{ctl: &p.Control, text: &p.Value, get: get, set: set}
		},
		problem: problemEdit,
		said: func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
			return SnapshotField{*b.text, b.get(n, rt.locale())}, n.attrs["secret"].Raw != "true"
		},
		tidy:   func(n *Node, raw string) string { return tidyFormat(n.attrs["format"].Raw, raw) },
		pretty: func(n *Node, value string) string { return showFormat(n.attrs["format"].Raw, value) },
		init:   initText,
		input:  inputEdit, drawTextInput: textEdit,
		label: func(r *renderer, n *Node) (labelMode, bool) {
			if readsMarkdown(r, n) {
				return labelGroup, true
			}
			if isMarkdown(n) && writesRich(r, n) {
				return labelGroup, true
			}
			return labelFor, manyLines(n)
		},
	})
}

func problemEdit(rt *Runtime, n *Node, value string) string {
	// We count the length as the browser does: in UTF-16 units.
	if limit, _ := strconv.Atoi(n.attrs["maxlength"].Raw); limit > 0 && len(utf16.Encode([]rune(value))) > limit {
		return fmt.Sprintf(rt.locale().msg("too-long"), limit)
	}
	name := n.attrs["format"].Raw
	if f, ok := formats[name]; ok && !f.valid(f.clean(value)) {
		return rt.locale().msg("bad-" + name)
	}
	return ""
}

func manyLines(n *Node) bool {
	lines := n.attrs["lines"].Raw
	return lines != "" && lines != "1"
}

func inputEdit(r *renderer, ct control) {
	n := ct.n
	at := with(r.common(ct), on("readonly", ct.readonly),
		opt("maxlength", r.lit(n, "maxlength")), opt("data-format", r.lit(n, "format")),
		opt("data-mask", r.lit(n, "mask")), opt("placeholder", r.text(n, "placeholder")), opt("spellcheck", fieldSpelling(r.st, n)))
	if manyLines(n) {
		textarea := func(extra ...attr) {
			r.tag("textarea", with(with(at, a("class", "sf-input sf-text"), a("rows", r.lit(n, "lines"))), extra...)...)
			r.esc(ct.value)
			r.end("textarea")
		}
		if isMarkdown(n) {
			inputMarkdown(r, ct, textarea) // a field with formatting has its own toolbar; it does not get tools
			return
		}
		r.withTools(ct, func() { textarea() })
		return
	}
	f := formats[r.lit(n, "format")]
	if f.typ == "" {
		f.typ = "text"
	}
	if r.lit(n, "secret") == "true" {
		// A password does not return to the page: the field shows only that the program already has some value. An
		// empty field with such a marker is not sent, so replacing the element alone erases nothing.
		kept := ct.value != ""
		r.tag("input", with(at, a("type", "password"), a("class", "sf-input"), a("autocomplete", "off"),
			on("data-sf-kept", kept), when(kept, a("placeholder", "••••••••")))...)
		r.b.WriteString("\n")
		return
	}
	input := func() {
		r.tag("input", with(at, a("type", f.typ), a("class", "sf-input"), opt("value", ct.value), opt("inputmode", f.mode))...)
	}
	if !r.withTools(ct, input) {
		r.b.WriteString("\n")
	}
}

// textEdit: a field in a frame; several lines are a frame for that many lines; a password shows only that it is
// there.
func textEdit(t *texter, ct control, w int, c textCtx) block {
	n := ct.n
	if manyLines(n) {
		lines, _ := strconv.Atoi(n.attrs["lines"].Raw)
		return t.area(ct, ct.value, lines, w)
	}
	value := ct.value
	if n.attrs["secret"].Raw == "true" && value != "" {
		value = "********"
	}
	return block{t.box(ct, value, t.fieldWidth(n, w, c), false, "")}
}
