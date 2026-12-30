package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strings"
)

//go:embed assets/note.css
var noteCSS string

//go:embed assets/note.js
var noteJS string

// Note is the program side of <note>. With format="markdown" the text is Markdown, also when the program sets it;
// with format="mermaid" it is a Mermaid diagram.
type Note struct {
	Text string
	Control
}

func init() {
	register("note", &element{
		category: "layout",
		defaults: map[string]string{"as": "line"},
		doc:      "Text for the user to read, such as an instruction or a state; the text is the content of the element.",
		docs: map[string]string{
			"as":              "What the text is.",
			"as=line":         "A short line.",
			"as=document":     "A longer text that keeps its lines and indents.",
			"as=badge":        "A short state, such as Draft or Approved, coloured by its tone.",
			"format":          "The language the text is written in.",
			"format=markdown": "Markdown, with headings, lists and links; the program supplies the converter.",
			"format=mermaid":  "A Mermaid diagram, drawn by the Markdown converter of the program as a mermaid code block.",
			"tone":            "The meaning of the text: neutral, info, success, warning or danger; the theme gives the colour.",
		},
		asserts: []AssertInfo{
			{Test: `not(string(@format) != '' and string(@as) = 'badge')`, Code: CodeConflict, Message: `<note as="badge"> is one short text and cannot have "format"`},
		},
		// as="document": a longer text to read (instructions, a licence), with the division into lines kept.
		attrs: attrs(stateAttrs, map[string]attrSpec{"as": enum("line", "document", "badge"), "tone": textRef, "format": enum("markdown", "mermaid")}),
		text:  true, flow: true, leaf: true, css: noteCSS, js: noteJS,
		goType: reflect.TypeFor[Note](),
		bind: func(field any) *binding {
			p := field.(*Note)
			return &binding{ctl: &p.Control, text: &p.Text}
		},
		init: func(b *binding, n *Node, s staticState) { *b.text = n.Text },
		check: func(p *parser, n *Node) {
			if n.attrs["format"].Raw != "" && n.attrs["as"].Raw == "badge" {
				p.fail(n.Line, CodeConflict, "<note as=\"badge\"> is one short text and cannot have \"format\"")
			}
			if v, ok := n.attrs["tone"]; ok && !v.Ref && !slices.Contains(tones, v.Raw) {
				p.fail(n.Line, CodeBadValue, "tone=%q: expected one of %s", v.Raw, strings.Join(tones, ", "))
			}
		},
		render: renderNote, drawText: textNote,
	})
}

// tones is the named list of meanings of a note and a state badge.
var tones = []string{"neutral", "info", "success", "warning", "danger"}

func renderNote(r *renderer, n *Node, c ctx) {
	at := []attr{a("data-sf-node", n.Key)}
	class, tag, text := "sf-note", "p", r.st.content(n)
	switch r.lit(n, "as") {
	case "document":
		// tabindex: a scrolled field must be reachable from the keyboard.
		class, tag, text = class+" sf-document", "div", dedent(text)
		at = append(at, a("tabindex", "0"))
	case "badge":
		class += " sf-badge"
	}
	// The program or the file gives the meaning; the theme chooses the colour for it. An unknown meaning changes nothing.
	if tone := r.text(n, "tone"); slices.Contains(tones, tone) {
		class += " sf-tone-" + tone
	}
	converted, ok := "", false
	if format := r.lit(n, "format"); format != "" {
		tag, text = "div", dedent(text)
		src := text
		if format == "mermaid" {
			src = fenced("mermaid", text)
		}
		if converted, ok = r.markdown(n, src); ok {
			class += " sf-markdown"
		} else {
			class += " sf-plain"
		}
	}
	r.tag(tag, with([]attr{a("class", class)}, with(at, on("hidden", !r.st.boolProp(n, "visible", true)))...)...)
	if ok {
		r.b.WriteString(converted)
	} else {
		r.esc(text)
	}
	r.end(tag)
}

// markdown gives the text to the function the program plugged in (ADR 0021). Without it, e.g. in an HTML file alone,
// the note shows the source as plain text. The result is remembered, because the form is drawn several times per event.
func (r *renderer) markdown(n *Node, text string) (string, bool) {
	rt, ok := r.st.(*Runtime)
	if !ok || rt.Markdown == nil {
		return "", false
	}
	if was, ok := rt.converted[n.Key]; ok && was[0] == text {
		return was[1], true
	}
	if rt.converted == nil {
		rt.converted = map[string][2]string{}
	}
	out := string(rt.Markdown([]byte(text)))
	rt.converted[n.Key] = [2]string{text, out}
	return out, true
}

// fenced: the diagram as a markdown code block with a language (ADR 0021 point 9). The program's converter draws it
// the same way as a block in a markdown note, so the diagram needs no separate hook. The fence is longer than the
// longest run of ` characters in the text, so that the text does not close the block.
func fenced(lang, text string) string {
	run, longest := 0, 0
	for _, c := range text {
		if c == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", max(3, longest+1))
	return fence + lang + "\n" + text + "\n" + fence + "\n"
}

// needsMarkdown tells whether the form has text that needs a converter (markdown and diagram).
func needsMarkdown(n *Node) bool {
	f := n.attrs["format"].Raw
	return f == "markdown" || f == "mermaid" || slices.ContainsFunc(n.Children, needsMarkdown)
}

// dedent removes the common indentation of lines that the text got from the indentation of the form file. The first
// line has no indentation (the element content is trimmed), so it does not count.
func dedent(s string) string {
	lines := strings.Split(normalizeEOL(s), "\n")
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

// textNote: the text alone, wrapped to the width; document, markdown and diagram (as source) without the file's
// indentation.
func textNote(t *texter, n *Node, w int, c textCtx) block {
	text := t.st.content(n)
	if n.attrs["as"].Raw == "document" || n.attrs["format"].Raw != "" {
		text = dedent(text)
	}
	if strings.TrimSpace(text) == "" {
		return nil
	}
	return wrap(text, w)
}
