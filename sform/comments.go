package sform

import (
	_ "embed"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Element <comments>: uwagi przeglądających (ADR 0056, „Dalej”): kto, kiedy, treść i czy uwaga jest załatwiona,
// pod nimi pole nowej uwagi. Listę daje program; „Dodaj uwagę” woła onadd z tekstem w Comments.Draft (program
// zapisuje uwagę i czyści szkic), „Oznacz jako załatwioną” woła onresolve z numerem w Comments.Chosen. Tak przegląd
// dokumentu albo zmiany zostawia ślad, kto co zgłosił i jak to zamknięto.

//go:embed assets/comments.css
var commentsCSS string

// Comments is the program side of <comments>. Draft holds the text of a new comment the user is writing; Chosen
// is the index of the comment the user marked as resolved, set before onresolve is called.
type Comments struct {
	Items  []Comment
	Draft  string
	Chosen int
	Control
}

// Comment is one remark of a reviewer.
type Comment struct {
	Author   string
	At       time.Time
	Text     string
	Resolved bool
}

func init() {
	register("comments", &element{
		doc: "Remarks of the reviewers: who, when, what and whether it is resolved, with a field for a new remark. The program keeps the list.",
		docs: map[string]string{
			"onadd":     "The procedure called when the user adds a remark; the program saves it.",
			"onresolve": "The procedure called when the user marks a remark as resolved.",
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{"name": required(name), "caption": textRef, "onadd": event, "onresolve": event}),
		flow:  true, leaf: true, css: commentsCSS,
		goType: reflect.TypeFor[Comments](),
		bind:   func(field any) *binding { p := field.(*Comments); return &binding{ctl: &p.Control, ext: p} },
		preview: func(p *previewer, _ *Node) any {
			at := func(day, hour int) time.Time {
				y, m, d := p.now.Date()
				return time.Date(y, m, d-day, hour, 15, 0, 0, time.Local)
			}
			return &Comments{Items: []Comment{
				{Author: "Ewa Sowa", At: at(2, 9), Text: "Section 4: the sampling plan does not say who keeps the records.", Resolved: true},
				{Author: "Jan Kos", At: at(1, 14), Text: "Please add the reference to the calibration procedure."},
			}}
		},
		accept: func(rt *Runtime, n *Node, b *binding, values map[string]any, seen *snapshot, touched map[string]bool) []change {
			text, ok := values[n.Key].(string)
			c := b.ext.(*Comments)
			if ok && seen.clickable[n.Key] && text != c.Draft {
				c.Draft = text
				touched[n.Key] = true
			}
			return nil
		},
		event: func(rt *Runtime, n *Node, b *binding, arg string) {
			c := b.ext.(*Comments)
			switch verb, i := actArg(arg, len(c.Items)); verb {
			case "add":
				if strings.TrimSpace(c.Draft) != "" {
					callOn(rt, n, "onadd")
				}
			case "resolve":
				if i >= 0 && !c.Items[i].Resolved {
					c.Chosen = i
					callOn(rt, n, "onresolve")
				}
			}
		},
		render: renderComments, drawText: textComments,
	})
}

func commentsOf(st state, n *Node) *Comments {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(*Comments)
	}
	return &Comments{}
}

func renderComments(r *renderer, n *Node, c ctx) {
	cs := commentsOf(r.st, n)
	_, adds := n.attrs["onadd"]
	_, resolves := n.attrs["onresolve"]
	enabled := r.partOpen(n, c, "sf-comments", "comments")
	layout := r.st.loc().dateLayout() + " 15:04"
	if len(cs.Items) == 0 {
		r.partNone("sf-comments-none", "no-comments")
	} else {
		r.tag("ol")
		for i, x := range cs.Items {
			class := "sf-comment-item"
			if x.Resolved {
				class += " sf-comment-done"
			}
			r.tag("li", a("class", class))
			r.b.WriteString(`<div class="sf-comment-head"><span class="sf-comment-author">`)
			r.esc(x.Author)
			r.b.WriteString(`</span><span class="sf-comment-at">`)
			if !x.At.IsZero() {
				r.esc(x.At.Format(layout))
			}
			r.b.WriteString("</span>")
			switch {
			case x.Resolved:
				r.b.WriteString(`<span class="sf-comment-state sf-tone-success">`)
				r.esc(r.message("resolved"))
				r.b.WriteString("</span>")
			case resolves:
				r.actButton(n, "sf-comment-resolve", "resolve:"+strconv.Itoa(i), "success", r.message("resolve"), enabled)
			}
			r.b.WriteString(`</div><div class="sf-comment-text">`)
			r.esc(x.Text)
			r.b.WriteString("</div>")
			r.end("li")
		}
		r.end("ol")
	}
	if adds {
		r.tag("div", a("class", "sf-comment-new"))
		r.tag("textarea", a("class", "sf-input sf-text"), a("id", r.id(n)+"-draft"), a("rows", "2"), a("data-sf-value", n.Key),
			a("placeholder", r.message("comment-draft")), a("aria-label", r.message("comment-draft")), on("disabled", !enabled))
		r.b.WriteString("\n")
		r.esc(cs.Draft)
		r.b.WriteString("</textarea>")
		r.actButton(n, "sf-button", "add", "add", r.message("add-comment"), enabled)
		r.end("div")
	}
	r.end("div")
}

// textComments: uwaga od kreski, nagłówek z autorem, czasem i stanem, treść wcięta.
func textComments(t *texter, n *Node, w int, c textCtx) block {
	cs := commentsOf(t.st, n)
	var out block
	if len(cs.Items) == 0 {
		out = block{t.cut(t.msg("no-comments"), w)}
	}
	layout := t.st.loc().dateLayout() + " 15:04"
	for _, x := range cs.Items {
		head := x.Author
		if !x.At.IsZero() {
			head += ", " + x.At.Format(layout)
		}
		if x.Resolved {
			head += " [" + t.msg("resolved") + "]"
		}
		out = append(out, "- "+t.cut(head, w-2))
		for _, s := range wrap(x.Text, w-2) {
			out = append(out, "  "+t.cut(s, w-2))
		}
	}
	if _, ok := n.attrs["onadd"]; ok {
		out = append(out, t.cut("[+ "+t.msg("add-comment")+"]", w))
	}
	return t.partLabel(n, "caption", w, out)
}
