package sform

import (
	_ "embed"
	"reflect"
	"strconv"
)

// Element <transfer>: dwa panele, „Dostępne” i „Wybrane”. Użytkownik przenosi pozycje między nimi, a przy
// ordered="true" układa też kolejność wybranych (ADR 0020).

//go:embed assets/transfer.css
var transferCSS string

// Transfer is the program side of <transfer>. Values holds the values of the chosen items: in the order the
// user has arranged when the file says ordered="true", otherwise in the order of all the items. A value that
// is not among the items is shown as it is, so nothing disappears unnoticed.
type Transfer struct {
	Values []string
	Control
}

func init() {
	base := attrs(valueControl, map[string]attrSpec{"source": {kind: kindSource}, "ordered": boolLit, "filterable": boolLit})
	delete(base, "update")
	register("transfer", &element{
		doc: "Two lists, available and chosen: the user moves items between them.",
		docs: map[string]string{
			"ordered":    "Whether the user also arranges the order of the chosen items.",
			"filterable": "Whether each list has a field that filters its items.",
		},
		asserts: []AssertInfo{
			{Test: `not(@source and item)`, Code: CodeConflict, Message: `items come either from "source" or from <item> elements, not both`},
			{Test: `@source or item`, Code: CodeMissingAttribute, Message: `needs <item> elements or a "source"`},
			{Test: `count(item) = count(distinct-values(item/string(@value)))`, Code: CodeConflict, Message: `<item> value is repeated`},
		},
		attrs:    base,
		children: []string{"item"},
		flow:     true, control: true, leaf: true, noCell: true,
		check: func(p *parser, n *Node) {
			checkItems(p, n)
			uniqueItems(p, n)
		},
		goType: reflect.TypeFor[Transfer](),
		bind:   func(field any) *binding { p := field.(*Transfer); return &binding{ctl: &p.Control, ext: p} },
		empty:  func(b *binding) bool { return len(b.ext.(*Transfer).Values) == 0 },
		need:   "required-item",
		said: func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
			items := rt.items(n)
			chosen, _ := b.ext.(*Transfer).split(items, n.attrs["ordered"].Raw == "true")
			var values []string
			for _, it := range chosen {
				values = append(values, it.Value)
			}
			return saidLabels(values, items), true
		},
		event: transferEvent,
		input: inputTransfer, drawTextInput: textTransfer,
		label: func(*renderer, *Node) (labelMode, bool) { return labelGroup, true },
		css:   transferCSS,
	})
}

// split dzieli pozycje na wybrane i dostępne.
func (p *Transfer) split(all []Item, ordered bool) (chosen, available []Item) {
	known, picked := map[string]Item{}, map[string]bool{}
	for _, it := range all {
		known[it.Value] = it
	}
	var strangers []Item
	for _, v := range p.Values {
		it, ok := known[v]
		switch {
		case picked[v]:
			continue
		case !ok:
			it = Item{Value: v, Caption: v}
			if !ordered {
				strangers = append(strangers, it)
			}
		}
		picked[v] = true
		if ordered {
			chosen = append(chosen, it)
		}
	}
	for _, it := range all {
		switch {
		case !picked[it.Value]:
			available = append(available, it)
		case !ordered:
			chosen = append(chosen, it)
		}
	}
	return append(chosen, strangers...), available
}

func transferEvent(rt *Runtime, n *Node, b *binding, arg string) {
	p, all, ordered := b.ext.(*Transfer), rt.items(n), n.attrs["ordered"].Raw == "true"
	chosen, available := p.split(all, ordered)
	m, ok := readMove(arg, append(append([]Item(nil), chosen...), available...))
	if !ok {
		return
	}
	changed := false
	switch m.Op {
	case "add", "place":
		for _, it := range available {
			if m.marked[it.Value] {
				chosen, changed = append(chosen, it), true
			}
		}
		if m.Op == "place" && ordered {
			var moved bool
			chosen, moved = rearrange(chosen, m)
			changed = changed || moved
		}
	case "remove":
		var kept []Item
		for _, it := range chosen {
			if !m.marked[it.Value] {
				kept = append(kept, it)
			}
		}
		chosen, changed = kept, len(kept) < len(chosen)
	case "up", "down":
		if ordered {
			chosen, changed = rearrange(chosen, m)
		}
	}
	if !changed {
		return
	}
	p.Values = make([]string, len(chosen))
	for i, it := range chosen {
		p.Values[i] = it.Value
	}
	if !ordered { // dołożone pozycje wracają na swoje miejsce w kolejności wszystkich
		chosen, _ = p.split(all, false)
		for i, it := range chosen {
			p.Values[i] = it.Value
		}
	}
	rt.changed(n)
}

func inputTransfer(r *renderer, ct control) {
	n, loc := ct.n, r.st.loc()
	p := &Transfer{}
	if rt, ok := r.st.(*Runtime); ok {
		p = rt.bound[n.Key].ext.(*Transfer)
	}
	ordered := r.lit(n, "ordered") == "true"
	chosen, available := p.split(r.st.items(n), ordered)
	usable := ct.enabled && !ct.readonly
	r.snap.clickable[n.Key] = usable
	panel := func(side string, items []Item, invalid bool) {
		id := ct.id + "-" + side
		r.tag("div", a("class", "sf-transfer-panel"))
		r.tag("span", a("id", id+"-name"), a("class", "sf-transfer-name"))
		r.esc(loc.msg(side))
		r.end("span")
		if side == "available" && ct.enabled && r.lit(n, "filterable") == "true" {
			// Szuka strona, wśród pozycji, które już ma; program dowiaduje się dopiero o przeniesieniu.
			r.tag("input", a("type", "search"), a("class", "sf-input sf-list-filter"), a("id", id+"-filter"), a("data-sf-filter", id),
				a("autocomplete", "off"), a("spellcheck", "false"), a("placeholder", loc.msg("search")), a("aria-label", loc.msg("search")+": "+loc.msg(side)), a("aria-controls", id))
			r.b.WriteString("\n")
			r.tag("span", a("class", "sf-list-none"), a("id", id+"-none"), a("role", "status"), a("data-text", loc.msg("lookup-none")))
			r.end("span")
		}
		r.list(ct, listBox{id: id, side: side, items: items, ordered: ordered && side == "chosen", usable: usable, invalid: invalid,
			name: []attr{a("aria-labelledby", id+"-name")}})
		r.end("div")
	}
	r.tag("div", a("class", "sf-transfer"), a("id", ct.id), a("role", "group"), opt("aria-label", ct.aria),
		when(ct.aria == "", a("aria-labelledby", ct.id+"-label")), opt("aria-describedby", ct.describedBy()))
	panel("available", available, false)
	if usable {
		r.tag("div", a("class", "sf-list-tools sf-transfer-between"))
		r.listButton(ct.id+"-available", "add", "right", "choose-item")
		r.listButton(ct.id+"-chosen", "remove", "left", "drop-item")
		r.end("div")
	}
	panel("chosen", chosen, ct.err != "")
	if usable && ordered {
		r.tag("div", a("class", "sf-list-tools"))
		r.listButton(ct.id+"-chosen", "up", "up", "move-up")
		r.listButton(ct.id+"-chosen", "down", "down", "move-down")
		r.end("div")
	}
	r.end("div")
}

// textTransfer: dwie ramki, „dostępne” i „wybrane”, obok siebie, gdy się mieszczą, inaczej jedna pod drugą.
func textTransfer(t *texter, ct control, w int, c textCtx) block {
	p := &Transfer{}
	if rt, ok := t.st.(*Runtime); ok {
		p = rt.bound[ct.n.Key].ext.(*Transfer)
	}
	ordered := ct.n.attrs["ordered"].Raw == "true"
	chosen, available := p.split(t.st.items(ct.n), ordered)
	tall := max(len(chosen), len(available)) // oba panele mają tę samą wysokość, jak na stronie
	panel := func(side string, items []Item, width int) block {
		lines := make(block, 0, tall)
		for i, it := range items {
			if ordered && side == "chosen" {
				lines = append(lines, strconv.Itoa(i+1)+". "+it.Caption)
			} else {
				lines = append(lines, it.Caption)
			}
		}
		for len(lines) < tall {
			lines = append(lines, "")
		}
		return t.frame(lines, width, t.msg(side), !ct.enabled)
	}
	half := (w - chars(1)) / 2
	if half < chars(8) {
		return stack(panel("available", available, w), panel("chosen", chosen, w))
	}
	return t.side([]block{panel("available", available, half), panel("chosen", chosen, half)}, []int{half, half}, chars(1))
}
