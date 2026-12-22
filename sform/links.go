package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Element <links>: zapisy powiązane z bieżącym (ADR 0056 pkt 1). Listę daje program; kliknięcie zapisu woła
// onopen z jego numerem w Links.Chosen, a przycisk „Dodaj powiązanie” (gdy jest onadd) woła onadd. Wyboru
// zapisu do dodania kontrolka nie robi: program otwiera do tego własne okno albo listę wyboru.

//go:embed assets/links.css
var linksCSS string

// Links is the program side of <links>: records related to this one, such as the cause of a corrective action
// or the change it led to. Chosen is the index of the record the user opened, set before onopen is called.
type Links struct {
	Items  []Link
	Chosen int
	Control
}

// Link is one related record.
type Link struct {
	Kind   string // how it is related, such as "Cause" or "Corrective action"
	Number string // its number, such as "NC-2026-014"
	Title  string
	State  string // its state in its own process, such as "Open"
	Tone   string // neutral, info, success, warning or danger; colours State
}

func init() {
	register("links", &element{
		doc: "Records related to the current one, such as the actions of a nonconformity. The program keeps the list.",
		docs: map[string]string{
			"onopen": "The procedure called when the user opens a related record.",
			"onadd":  "The procedure called when the user wants to add a link; the program lets them choose the record. Without it the list has no add button.",
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{"name": required(name), "caption": textRef, "onopen": event, "onadd": event}),
		flow:  true, leaf: true, css: linksCSS,
		goType: reflect.TypeFor[Links](),
		bind:   func(field any) *binding { p := field.(*Links); return &binding{ctl: &p.Control, ext: p} },
		preview: func(*previewer, *Node) any {
			return &Links{Items: []Link{
				{Kind: "Cause", Number: "NC-2026-014", Title: "Housing cracked in the drop test", State: "Closed", Tone: "success"},
				{Kind: "Corrective action", Number: "CAPA-2026-006", Title: "New housing material", State: "In progress", Tone: "warning"},
				{Kind: "Change", Number: "CHG-2026-021", Title: "Housing drawing, revision C", State: "Draft"},
			}}
		},
		event:  linksEvent,
		render: renderLinks, drawText: textLinks,
	})
}

func linksOf(st state, n *Node) []Link {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(*Links).Items
	}
	return nil
}

// linksEvent: open:<numer> otwiera zapis, add prosi o nowe powiązanie.
func linksEvent(rt *Runtime, n *Node, b *binding, arg string) {
	l := b.ext.(*Links)
	switch verb, i := actArg(arg, len(l.Items)); verb {
	case "open":
		if i >= 0 {
			l.Chosen = i
			callOn(rt, n, "onopen")
		}
	case "add":
		callOn(rt, n, "onadd")
	}
}

func renderLinks(r *renderer, n *Node, c ctx) {
	items := linksOf(r.st, n)
	_, opens := n.attrs["onopen"]
	_, adds := n.attrs["onadd"]
	enabled := r.partOpen(n, c, "sf-links", "links")
	if len(items) == 0 {
		r.partNone("sf-links-none", "no-links")
	} else {
		r.tag("ul")
		for i, l := range items {
			r.tag("li")
			if opens {
				r.tag("button", a("type", "button"), a("class", "sf-link"), a("data-sf-act", n.Key), a("data-sf-arg", "open:"+strconv.Itoa(i)),
					on("disabled", !enabled))
			} else {
				r.tag("div", a("class", "sf-link"))
			}
			r.linkParts(l)
			if opens {
				r.end("button")
			} else {
				r.end("div")
			}
			r.end("li")
		}
		r.end("ul")
	}
	if adds {
		r.actButton(n, "sf-link-add", "add", "add", r.message("add-link"), enabled)
	}
	r.end("div")
}

func (r *renderer) linkParts(l Link) {
	part := func(class, text string) {
		if text == "" {
			return
		}
		r.tag("span", a("class", class))
		r.esc(text)
		r.end("span")
	}
	part("sf-link-kind", l.Kind)
	part("sf-link-number", l.Number)
	part("sf-link-title", l.Title)
	if l.State != "" {
		class := "sf-link-state"
		if slices.Contains(tones, l.Tone) {
			class += " sf-tone-" + l.Tone
		}
		part(class, l.State)
	}
}

// textLinks: zapis w wierszu, rodzaj powiązania przed nim, stan w nawiasach kwadratowych.
func textLinks(t *texter, n *Node, w int, c textCtx) block {
	items := linksOf(t.st, n)
	var out block
	if len(items) == 0 {
		out = block{t.cut(t.msg("no-links"), w)}
	}
	for _, l := range items {
		var words []string
		for _, s := range []string{l.Kind + ":", l.Number, l.Title} {
			if s != "" && s != ":" {
				words = append(words, s)
			}
		}
		line := strings.Join(words, " ")
		if l.State != "" {
			line += " [" + l.State + "]"
		}
		for i, s := range wrap(line, w-2) {
			lead := "- "
			if i > 0 {
				lead = "  "
			}
			out = append(out, lead+t.cut(s, w-2))
		}
	}
	if _, ok := n.attrs["onadd"]; ok {
		out = append(out, t.cut("[+ "+t.msg("add-link")+"]", w))
	}
	return t.partLabel(n, "caption", w, out)
}
