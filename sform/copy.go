package sform

import "strconv"

// Copying a form or a part of it as text (ADR 0035 points 10 and 13). A container with copyable="true"
// gets a button with an icon in a live window; a click sends the "copy" event with the current values of the page,
// and the answer carries the text that the page puts on the clipboard.

const (
	copyWidthDefault = 80
	copyWidthMax     = 120 // a wider copy does not fit in an ordinary mail or ticket window
)

// copyButton draws the copy button of a container; only in a live window, because without a server there is nobody
// to compose the text.
func (r *renderer) copyButton(n *Node, caption string) {
	if r.live == nil || r.lit(n, "copyable") != "true" {
		return
	}
	label := r.message("copy-text")
	if caption != "" {
		label += ": " + caption
	}
	r.tag("button", a("type", "button"), a("class", "sf-copy"), a("data-sf-copy", n.Key), a("title", r.message("copy-text")),
		a("aria-label", label), a("data-done", r.message("copied")), a("data-select", r.message("copy-select")),
		a("data-close", r.message("close-copy")))
	r.icon("copy")
	r.end("button")
}

// copyText is the text of the container that the "copy" event asks for; empty when the element does not allow
// copying or is not visible. The width is sent by the page (the width of the block on screen in characters).
func (rt *Runtime) copyText(key, width string) string {
	n := rt.form.byKey[key]
	if key == rt.form.Root.Key {
		n = rt.form.Root
	}
	if n == nil || n.attrs["copyable"].Raw != "true" || !rt.shownNode(n) {
		return ""
	}
	w, _ := strconv.Atoi(width)
	if w <= 0 {
		w = copyWidthDefault
	}
	return rt.form.textPart(rt, n, TextOptions{Width: min(w, copyWidthMax), Unicode: true})
}

// shownNode: the element and all the containers above it are visible.
func (rt *Runtime) shownNode(n *Node) bool {
	var walk func(at *Node) (found, shown bool)
	walk = func(at *Node) (bool, bool) {
		if at == n {
			return true, rt.boolProp(at, "visible", true)
		}
		for _, ch := range at.Children {
			if found, shown := walk(ch); found {
				return true, shown && rt.boolProp(at, "visible", true)
			}
		}
		return false, false
	}
	_, shown := walk(rt.form.Root)
	return shown
}

// textPart draws an element (container) with the footnotes under it; the whole form shows all the tabs in turn
// (ADR 0035 point 9), and a part is that container as it stands in the form.
func (f *Form) textPart(st state, n *Node, o TextOptions) string {
	t := f.texter(st, &o)
	t.allTabs = true
	var b block
	switch {
	case n == f.Root:
		b = t.form(n, o.Width)
	case vocabulary[n.Kind].drawText != nil:
		b = t.node(n, o.Width, textCtx{})
	default: // tab: a frame with its caption
		tag, dashed := groupState(t, n)
		b = t.framed(t.flow(n.Children, o.Width-4), o.Width, t.text(n, "caption"), tag, dashed)
	}
	return t.output(stack(b, t.footnotes(o.Width)), o.Color)
}
