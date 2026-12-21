package sform

import (
	"slices"
	"strconv"
)

// Układ dzieci kontenera (ADR 0046). Kontener mówi tylko, co stoi obok czego: layout (auto, vertical,
// horizontal, tabbed), fixed (układ się nie przestawia) i captions (tytuły obok kontrolek albo nad nimi).
// Współrzędnych ani wymiarów w pliku nie ma. Ten sam podział na odcinki liczy odbiorca HTML i tekstowy.

// Wartości atrybutu layout.
const (
	layoutAuto       = "auto"
	layoutVertical   = "vertical"
	layoutHorizontal = "horizontal"
	layoutTabbed     = "tabbed"
)

var layouts = []string{layoutAuto, layoutVertical, layoutHorizontal, layoutTabbed}

// Atrybuty układu kontenera, który układa dowolne dzieci (formularz, grupa).
var layoutAttrs = map[string]attrSpec{
	"layout":   enum(layouts...),
	"fixed":    fixedAttr,
	"captions": captionsAttr,
}

// fixed i captions przechodzą w dół (inherit.go); te same reguły w każdym elemencie, który je przyjmuje.
var (
	fixedAttr    = down(boolLit)
	captionsAttr = down(enum("beside", "above"))
)

// layoutOf: tryb układu kontenera, także zmieniony przez program (var, klamra).
func layoutOf(st state, n *Node) string {
	if v, _ := st.textProp(n, "layout"); slices.Contains(layouts, v) {
		return v
	}
	return layoutAuto
}

func fixedOf(n *Node) bool { return n.attrs["fixed"].Raw == "true" }

// fieldLike: element stoi w kolumnie tytułów jak pole (kontrolka z wartością, pole złożone z kilku).
func fieldLike(n *Node) bool {
	spec := vocabulary[n.Kind]
	return spec.control || spec.compound
}

// region: kontener, który w trybie auto staje obok innych takich, jeśli się mieszczą.
func region(n *Node) bool { return vocabulary[n.Kind].region }

// above: tytuł kontrolki stoi nad nią. Bez atrybutu captions decyduje rodzaj: kontrolki szerokie z natury
// (wiele wierszy, lista, macierz) mają tytuł nad sobą, jednowierszowe obok.
func (r *renderer) above(n *Node) bool {
	switch n.attrs["captions"].Raw {
	case "above":
		return true
	case "beside":
		return false
	}
	if spec := vocabulary[n.Kind]; spec.label != nil {
		_, top := spec.label(r, n)
		return top
	}
	return false
}

// titled: pole potrzebuje kolumny tytułów, bo ma tytuł obok siebie: stały niepusty albo zmienny (var, klamra),
// także gdy teraz jest pusty, żeby układ nie skakał w trakcie pracy. Pole z tytułem nad sobą i kontrolka, która
// niesie podpis sama (pole wyboru), kolumny nie potrzebują. Ukrycie pola nie ma znaczenia z tego samego powodu.
// Odcinek, w którym żadne pole nie ma tytułu, nie ma kolumny tytułów (ADR 0046 pkt 12); odbiorca tekstowy
// i tak nie zostawia miejsca na pustą kolumnę, bo jej szerokość to najdłuższy tytuł.
func (r *renderer) titled(n *Node) bool {
	if r.above(n) {
		return false
	}
	if spec := vocabulary[n.Kind]; spec.render == nil && spec.label != nil {
		if mode, _ := spec.label(r, n); mode == labelOwn {
			return false
		}
	}
	if v, ok := n.attrs["caption"]; ok && (v.Raw != "" || v.Ref) {
		return true
	}
	return r.tree != nil && r.tree.Variable(n, "caption")
}

// run to odcinek dzieci rysowany razem: pola w kolumnie tytułów, kontenery w rzędzie albo jeden element.
type run struct {
	kind string // "fields", "row" albo "one"
	kids []*Node
}

// runs dzieli dzieci według trybu: w auto i vertical kolejne pola tworzą jedną siatkę; w auto kolejne
// kontenery jeden rząd, który się zawija.
func runs(kids []*Node, layout string) []run {
	if layout == layoutHorizontal {
		return []run{{"row", kids}}
	}
	var out []run
	for i := 0; i < len(kids); {
		j := i + 1
		switch {
		case fieldLike(kids[i]):
			for j < len(kids) && fieldLike(kids[j]) {
				j++
			}
			out = append(out, run{"fields", kids[i:j]})
		case layout == layoutAuto && region(kids[i]):
			for j < len(kids) && region(kids[j]) {
				j++
			}
			kind := "row"
			if j-i == 1 {
				kind = "one"
			}
			out = append(out, run{kind, kids[i:j]})
		default:
			out = append(out, run{"one", kids[i:j]})
		}
		i = j
	}
	return out
}

// --- odbiorca HTML ---

// arrange rysuje dzieci kontenera n według jego układu.
func (r *renderer) arrange(n *Node, c ctx) {
	r.arrangeAs(n, n.Children, layoutOf(r.st, n), c)
}

// arrangeAs rysuje dzieci w podanym trybie; owner to kontener, który je trzyma (stałość, zakładki).
func (r *renderer) arrangeAs(owner *Node, kids []*Node, layout string, c ctx) {
	if layout == layoutTabbed {
		r.tabbed(owner, kids, c)
		return
	}
	fixed := fixedOf(owner)
	for _, rn := range runs(kids, layout) {
		switch rn.kind {
		case "fields":
			class := "sf-fields"
			untitled := !slices.ContainsFunc(rn.kids, r.titled)
			if untitled {
				class += " sf-untitled"
			}
			if fixed {
				class += " sf-fixed"
			}
			r.tag("div", a("class", class))
			r.b.WriteString("\n")
			r.flow(rn.kids, ctx{fields: true, untitled: untitled, fallback: c.fallback, shown: c.shown})
			r.end("div")
		case "row":
			r.side(rn.kids, fixed, c)
		default:
			r.node(rn.kids[0], c)
		}
	}
}

// side: dzieci obok siebie. Bez width="fill" dzielą szerokość po równo i zawijają się poniżej najmniejszej
// szerokości; gdy któreś ma width="fill", pozostałe biorą tyle, ile potrzebują. Pola stoją z tytułem w swojej komórce.
func (r *renderer) side(kids []*Node, fixed bool, c ctx) {
	class := "sf-hz"
	if slices.ContainsFunc(kids, func(k *Node) bool { return k.attrs["width"].Raw == "fill" }) {
		class += " sf-hz-fill"
	}
	if fixed {
		class += " sf-fixed"
	}
	r.tag("div", a("class", class))
	r.b.WriteString("\n")
	for _, k := range kids {
		r.tag("div", a("class", "sf-hz-item"+r.sizing(k)))
		inner := c
		if fieldLike(k) {
			inner = ctx{row: true, fallback: c.fallback, shown: c.shown}
		}
		r.node(k, inner)
		r.end("div")
	}
	r.end("div")
}

// tabbed: każde dziecko to karta z napisem z jego caption (pusty, gdy go nie ma). Karta bez skryptu: pole
// radiowe, jego etykieta i panel; resztę robi arkusz. Grupa w karcie traci ramkę: jej tytuł jest na karcie.
func (r *renderer) tabbed(owner *Node, kids []*Node, c ctx) {
	class := "sf-tabs"
	if fixedOf(owner) {
		class += " sf-fixed"
	}
	r.tag("div", a("class", class), a("data-sf-tabs", owner.Key))
	r.b.WriteString("\n")
	open := tabOpen(r.st, owner, kids)
	for i, k := range kids {
		id := r.id(owner) + "-" + strconv.Itoa(i)
		caption := r.text(k, "caption")
		at, visible := r.container(k)
		r.tag("input", with(at, a("type", "radio"), a("class", "sf-tab-radio"), a("name", r.id(owner)), a("id", id), on("checked", k == open))...)
		r.tag("label", with(at, a("class", "sf-tab-label"), a("for", id))...)
		r.icon(r.lit(k, "icon"))
		r.esc(caption)
		r.end("label")
		r.tag("div", with(at, a("class", "sf-tab-panel"))...)
		r.b.WriteString("\n")
		inner := ctx{fallback: caption, shown: c.shown && visible}
		if body := vocabulary[k.Kind].tabBody; body != nil {
			body(r, k, inner)
		} else {
			r.arrangeAs(owner, []*Node{k}, layoutVertical, inner)
		}
		r.end("div")
	}
	r.end("div")
}

// tabOpen: karta otwarta przez użytkownika albo przez SetFocus, a gdy jej nie ma albo jest ukryta, pierwsza widoczna.
func tabOpen(st state, owner *Node, kids []*Node) *Node {
	want := st.opened(owner)
	var first *Node
	for _, k := range kids {
		if !st.boolProp(k, "visible", true) {
			continue
		}
		if k.Key == want {
			return k
		}
		if first == nil {
			first = k
		}
	}
	return first
}

// --- odbiorca tekstowy ---

// arrange rysuje dzieci kontenera według jego układu; fixed nie zmienia wyniku, bo terminal nie przewija
// w bok (ADR 0046 pkt 11): co się nie mieści, idzie niżej.
func (t *texter) arrange(n *Node, w int) block {
	return t.arrangeAs(n, n.Children, layoutOf(t.st, n), w)
}

func (t *texter) arrangeAs(owner *Node, kids []*Node, layout string, w int) block {
	if layout == layoutTabbed {
		return t.tabbed(owner, kids, w)
	}
	var parts []block
	for _, rn := range runs(kids, layout) {
		switch rn.kind {
		case "fields":
			parts = append(parts, t.fields(rn.kids, w))
		case "row":
			parts = append(parts, t.sideBySide(rn.kids, w))
		default:
			parts = append(parts, t.node(rn.kids[0], w, textCtx{}))
		}
	}
	return stack(parts...)
}

// fields: tytuły obok pól w jednej kolumnie; w wąskim wyniku i przy captions="above" tytuł nad polem.
func (t *texter) fields(kids []*Node, w int) block {
	var shown []*Node
	for _, k := range kids {
		if t.st.boolProp(k, "visible", true) {
			shown = append(shown, k)
		}
	}
	narrow := t.page < chars(narrowPageRem)
	labels := make([]string, len(shown))
	lw := 0 // kolumna tytułów: najdłuższy tytuł pola, które stoi obok
	for i, k := range shown {
		labels[i] = t.label(k)
		if !t.html().above(k) {
			lw = max(lw, cells(labels[i]))
		}
	}
	var out block
	for i, k := range shown {
		out = append(out, t.fieldCell(k, labels[i], lw, w, narrow || t.html().above(k))...)
	}
	return out
}

// sideBySide: tyle kolumn, ile zmieści się przy najmniejszej szerokości kolumny z arkusza; reszta niżej.
func (t *texter) sideBySide(kids []*Node, w int) block {
	var shown []*Node
	for _, k := range kids {
		if t.st.boolProp(k, "visible", true) {
			shown = append(shown, k)
		}
	}
	gap := chars(1)
	per := min(max((w+gap)/(chars(panelMinRem)+gap), 1), max(len(shown), 1))
	colW := (w - gap*(per-1)) / per
	var rows []block
	for start := 0; start < len(shown); start += per {
		var row []block
		var widths []int
		for _, k := range shown[start:min(start+per, len(shown))] {
			b := t.node(k, colW, textCtx{})
			if fieldLike(k) { // pole z tytułem w swojej komórce: obok albo nad nim
				label := t.label(k)
				b = t.fieldCell(k, label, cells(label), colW, t.html().above(k))
			}
			row, widths = append(row, b), append(widths, colW)
		}
		rows = append(rows, t.side(row, widths, gap))
	}
	return stack(rows...)
}

// tabbed: pasek napisów kart (otwarta w nawiasach), pod nim ramka z treścią otwartej karty.
func (t *texter) tabbed(owner *Node, kids []*Node, w int) block {
	var shown []*Node
	for _, k := range kids {
		if t.st.boolProp(k, "visible", true) {
			shown = append(shown, k)
		}
	}
	if len(shown) == 0 {
		return nil
	}
	open := tabOpen(t.st, owner, kids)
	var pieces []string
	for _, k := range shown {
		caption := t.text(k, "caption")
		if tag, _ := groupState(t, k); tag != "" {
			caption += " " + t.paint(styleMuted, tag)
		}
		if k == open {
			caption = t.g.tabOpen + caption + t.g.tabShut
		} else {
			caption = "  " + caption + "  "
		}
		pieces = append(pieces, caption)
	}
	strip := t.inline(pieces, w, 0)
	panel := func(k *Node, caption string) block {
		tag, dashed := groupState(t, k)
		var body block
		if draw := vocabulary[k.Kind].tabBodyText; draw != nil {
			body = draw(t, k, w-4)
		} else {
			body = t.arrangeAs(owner, []*Node{k}, layoutVertical, w-4)
		}
		return t.framed(body, w, caption, tag, dashed)
	}
	if !t.allTabs {
		return stack(strip, panel(open, ""))
	}
	// Kopia całego formularza: pasek mówi, która karta była otwarta, a pod nim każda we własnej ramce z napisem.
	all := []block{strip}
	for _, k := range shown {
		all = append(all, panel(k, t.text(k, "caption")))
	}
	return stack(all...)
}

// fieldCell to jedno pole w kolumnie tytułów: tytuł w swojej kolumnie i pole obok, albo tytuł nad polem.
func (t *texter) fieldCell(n *Node, label string, lw, w int, top bool) block {
	if lw == 0 && !top {
		return t.body(n, w, textCtx{fields: true})
	}
	if top || lw > w/2 {
		b := t.body(n, w, textCtx{fields: true})
		if label == "" {
			return b
		}
		return append(block(wrap(label, w)), b...)
	}
	b := t.body(n, w-lw-2, textCtx{fields: true})
	return t.side([]block{wrap(label, lw), b}, []int{lw, w - lw - 2}, 2)
}
