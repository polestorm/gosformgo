package sform

import "strconv"

// Kopiowanie formularza albo jego części jako tekst (ADR 0035 pkt 10 i 13). Kontener z copyable="true"
// dostaje w żywym oknie przycisk z ikoną; kliknięcie wysyła zdarzenie "copy" z bieżącymi wartościami strony,
// a odpowiedź niesie tekst, który strona oddaje do schowka.

const (
	copyWidthDefault = 80
	copyWidthMax     = 120 // szersza kopia nie mieści się w zwykłym oknie poczty ani zgłoszenia
)

// copyButton rysuje przycisk kopiowania kontenera; tylko w żywym oknie, bo bez serwera nie ma kto złożyć tekstu.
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

// copyText to tekst kontenera, o który prosi zdarzenie "copy"; pusty, gdy element nie pozwala się kopiować
// albo nie jest widoczny. Szerokość przysyła strona (szerokość bloku na ekranie w znakach).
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

// shownNode: element i wszystkie kontenery nad nim są widoczne.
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

// textPart rysuje element (kontener) z przypisami pod nim; cały formularz pokazuje wszystkie zakładki po kolei
// (ADR 0035 pkt 9), a część to ten kontener tak, jak stoi w formularzu.
func (f *Form) textPart(st state, n *Node, o TextOptions) string {
	t := f.texter(st, &o)
	t.allTabs = true
	var b block
	switch {
	case n == f.Root:
		b = t.form(n, o.Width)
	case vocabulary[n.Kind].drawText != nil:
		b = t.node(n, o.Width, textCtx{})
	default: // zakładka: ramka z jej podpisem
		tag, dashed := groupState(t, n)
		b = t.framed(t.flow(n.Children, o.Width-4), o.Width, t.text(n, "caption"), tag, dashed)
	}
	return t.output(stack(b, t.footnotes(o.Width)), o.Color)
}
