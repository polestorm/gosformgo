package sform

import (
	_ "embed"
	"strconv"
)

// A field with markdown text (ADR 0025): <edit lines="8" format="markdown">. The toolbar inserts marks in the field on
// the page, and the program gets plain text. The preview and read-only text are drawn by a converter the program plugs in.

//go:embed assets/markdown.css
var markdownCSS string

//go:embed assets/markdown.js
var markdownJS string

// markdownTools are the toolbar buttons: action, shortcut key and drawing. The drawings are our own, except those that
// already have a meaning in the icon list.
var markdownTools = []struct{ op, key, drawing string }{
	{"heading", "", `<path d="M6 5v14M18 5v14M6 12h12"/>`},
	{"bold", "B", `<path d="M7 5h6a3.5 3.5 0 0 1 0 7H7zM7 12h7a3.5 3.5 0 0 1 0 7H7z"/>`},
	{"italic", "I", `<path d="M10 5h7M7 19h7M14 5l-4 14"/>`},
	{"strike", "", `<path d="M4 12h16M16.5 8c-.4-1.8-2.1-3-4.5-3-2.6 0-4.5 1.2-4.5 3.3 0 1.3.8 2.4 2.3 3.7M7.5 16c.4 1.8 2.1 3 4.5 3 2.6 0 4.5-1.3 4.5-3.4 0-1.4-.7-2.6-1.7-3.6"/>`},
	{"bullets", "", icons["list"]},
	{"numbers", "", `<path d="M10 6h10M10 12h10M10 18h10M3.8 5l1.5-1v5M3.6 15.4a1.4 1.4 0 0 1 2.6.7c0 1-2.6 2.2-2.6 3.4h2.8"/>`},
	{"tasks", "", icons["task"]},
	{"quote", "", `<path d="M5 5v14M10 7h10M10 12h10M10 17h6"/>`},
	{"code", "", `<path d="m8 7-5 5 5 5M16 7l5 5-5 5"/>`},
	{"link", "K", icons["link"]},
}

// spellingDrawing: letters with a tick, our own drawing.
const spellingDrawing = `<path d="M3 16 7.5 5h1L13 16M4.6 12.5h6.8M14 18.5l2.5 2.5L21 15.5"/>`

const eyeDrawing = `<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/><circle cx="12" cy="12" r="3"/>`

const sourceDrawing = `<path d="M3 6h18v12H3zM6.5 14.5v-5l2.5 3 2.5-3v5M16 9.5v5M14 12.7l2 2 2-2"/>`

func isMarkdown(n *Node) bool { return n.attrs["format"].Raw == "markdown" }

// readsMarkdown: a field that cannot be changed shows the finished text instead of the source.
func readsMarkdown(r *renderer, n *Node) bool {
	rt, ok := r.st.(*Runtime)
	_, named := n.attrs["name"]
	return ok && rt.Markdown != nil && isMarkdown(n) && (!named || rt.boolProp(n, "readonly", false))
}

func drawIcon(r *renderer, drawing string) {
	r.b.WriteString(`<svg class="sf-svg" viewBox="0 0 24 24" aria-hidden="true">` + drawing + `</svg>`)
}

func inputMarkdown(r *renderer, ct control, textarea func(extra ...attr)) {
	n, loc := ct.n, r.st.loc()
	converted, can := r.markdown(n, ct.value)
	if readsMarkdown(r, n) {
		r.tag("div", a("class", "sf-input sf-markdown sf-markdown-read"), a("id", ct.id), a("role", "group"), a("tabindex", "0"),
			when(ct.aria == "", a("aria-labelledby", ct.id+"-label")), opt("aria-label", ct.aria), opt("aria-describedby", ct.describedBy()))
		r.b.WriteString(converted)
		r.end("div")
		return
	}
	rt, _ := r.st.(*Runtime)
	both := can && rt.RichText // two views: the finished text and the source
	rich := both && writesRich(r, n)
	preview := can && !both && r.st.opened(n) == "preview"
	r.tag("div", a("class", "sf-markdown-edit"), a("data-sf-markdown", ct.id), opt("spellcheck", fieldSpelling(r.st, n)))
	r.tag("div", a("class", "sf-markdown-bar"), a("role", "toolbar"), a("aria-label", loc.msg("md-tools")), a("aria-controls", ct.id))
	button := func(id, text string, at ...attr) {
		r.tag("button", with([]attr{a("type", "button"), a("class", "sf-button sf-icon"), a("id", ct.id+"-"+id), a("title", text), a("aria-label", text)}, at...)...)
	}
	for i, tool := range markdownTools {
		if rich && tool.op == "quote" {
			continue // not in this view yet; existing ones stay as they are
		}
		text, keys := loc.msg("md-"+tool.op), ""
		if tool.key != "" {
			text, keys = text+" (Ctrl/⌘ "+tool.key+")", "Control+"+tool.key+" Meta+"+tool.key
		}
		// The Tab key stops on the toolbar once; the arrows move over the buttons.
		button(tool.op, text, a("data-sf-md", tool.op), opt("aria-keyshortcuts", keys), when(i > 0, a("tabindex", "-1")), on("disabled", !ct.enabled || preview))
		drawIcon(r, tool.drawing)
		r.b.WriteString("</button>")
	}
	if can {
		r.snap.clickable[n.Key] = r.snap.shown[n.Key]
	}
	// The user switches spelling in this field separately, when the form gives a switch (ADR 0033).
	if r.root.attrs["spellingswitch"].Raw == "true" && fieldSpelling(staticState{}, n) != "false" { // turned off in the file
		checks, set := r.st.spelling(n.Key)
		if !set {
			checks = formSpelling(r.st, r.root)
		}
		button("spelling", loc.msg("md-spelling"), a("data-sf-spelling", ct.key), a("aria-pressed", strconv.FormatBool(checks)), on("data-sf-own", set), a("tabindex", "-1"))
		drawIcon(r, spellingDrawing)
		r.b.WriteString("</button>")
	}
	if both {
		button("source", loc.msg("md-source"), a("data-sf-source", ct.key), a("aria-pressed", map[bool]string{true: "false", false: "true"}[rich]))
		drawIcon(r, sourceDrawing)
		r.b.WriteString("</button>")
	} else if can {
		button("preview", loc.msg("md-preview"), a("data-sf-preview", ct.key), a("aria-pressed", map[bool]string{true: "true", false: "false"}[preview]))
		drawIcon(r, eyeDrawing)
		r.b.WriteString("</button>")
	}
	r.end("div")
	if rich {
		// The reason why the button did nothing; the script inserts the texts, the screen reader reads them.
		r.tag("p", a("class", "sf-rich-hint"), a("role", "status"), a("data-untouched", loc.msg("md-untouched")),
			a("data-framed", loc.msg("md-framed")), a("data-in-code", loc.msg("md-in-code")), a("data-one-block", loc.msg("md-one-block")),
			a("data-dropped", loc.msg("md-dropped")), a("data-images", loc.msg("md-images")), a("data-comments", loc.msg("md-comments")), a("data-numbers", loc.msg("md-numbers-changed")))
		r.end("p")
		drawLinkPanel(r, ct)
	}
	// The field stays under the preview, invisible: it holds the text and the height, so the form does not jump.
	r.tag("div", a("class", "sf-markdown-body"), on("data-sf-previewed", preview))
	if rich {
		inputRich(r, ct)
	} else {
		textarea(on("inert", preview))
	}
	if preview {
		r.tag("div", a("class", "sf-input sf-markdown sf-markdown-read"), a("role", "group"), a("tabindex", "0"), a("aria-label", loc.msg("md-preview")))
		r.b.WriteString(converted)
		r.end("div")
	}
	r.end("div")
	r.end("div")
}

// drawLinkPanel: text and address of a link. The fields are not form controls; only the editor's script reads them.
func drawLinkPanel(r *renderer, ct control) {
	loc := r.st.loc()
	r.tag("div", a("class", "sf-rich-link"), a("role", "dialog"), a("aria-label", loc.msg("md-link")), on("hidden", true))
	field := func(id, text string, at ...attr) {
		r.tag("label", a("for", ct.id+"-link-"+id))
		r.esc(text)
		r.end("label")
		r.tag("input", with([]attr{a("type", "text"), a("class", "sf-input"), a("id", ct.id+"-link-"+id), a("data-sf-link", id), a("autocomplete", "off")}, at...)...)
	}
	field("text", loc.msg("md-link-text"))
	field("address", loc.msg("md-link-address"), a("inputmode", "url"), a("spellcheck", "false"), a("autocapitalize", "off"), a("placeholder", "https://"), a("aria-describedby", ct.id+"-link-why"))
	r.tag("p", a("id", ct.id+"-link-why"), a("role", "alert"), a("data-bad", loc.msg("md-link-bad")))
	r.end("p")
	r.tag("div", a("class", "sf-buttons"))
	for _, b := range [][3]string{{"remove", "md-link-remove", ""}, {"cancel", "cancel-row", ""}, {"save", "save-row", " sf-primary"}} {
		r.tag("button", a("type", "button"), a("class", "sf-button"+b[2]), a("data-sf-link", b[0]))
		r.esc(loc.msg(b[1]))
		r.end("button")
	}
	r.end("div")
	r.end("div")
}
