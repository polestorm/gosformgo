package sform

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Element <sortlist>: lista, której kolejność układa użytkownik. Tu też leży to, co dzieli z <transfer>:
// przesuwanie pozycji, zdarzenie ze strony i sama lista w HTML (ADR 0020).

//go:embed assets/sortlist.css
var sortlistCSS string

//go:embed assets/sortlist.js
var sortlistJS string

// SortList is the program side of <sortlist>: the items in the order the user has arranged. It starts with
// the <item> elements of the form file, if there are any. An item that is Disabled keeps its place.
type SortList struct {
	Items []Item
	Control
}

func init() {
	base := attrs(valueControl)
	delete(base, "update")
	delete(base, "required") // lista zawsze ma jakąś kolejność
	register("sortlist", &element{
		doc:      "A list whose order the user arranges.",
		attrs:    base,
		children: []string{"item"},
		flow:     true, control: true, leaf: true, noCell: true,
		check:   func(p *parser, n *Node) { uniqueItems(p, n) },
		asserts: []AssertInfo{{Test: `count(item) = count(distinct-values(item/string(@value)))`, Code: CodeConflict, Message: `<item> value is repeated`}},
		goType:  reflect.TypeFor[SortList](),
		bind:    func(field any) *binding { p := field.(*SortList); return &binding{ctl: &p.Control, ext: p} },
		init: func(b *binding, n *Node, _ staticState) {
			if items := staticItems(n); len(items) > 0 {
				b.ext.(*SortList).Items = items
			}
		},
		preview: func(_ *previewer, n *Node) any { return &SortList{Items: previewItems(n.attrs["name"].Raw)} },
		event: func(rt *Runtime, n *Node, b *binding, arg string) {
			p := b.ext.(*SortList)
			if m, ok := readMove(arg, p.Items); ok {
				if items, changed := rearrange(p.Items, m); changed {
					p.Items = items
					rt.changed(n)
				}
			}
		},
		said: func(_ *Runtime, _ *Node, b *binding) (SnapshotField, bool) {
			items := b.ext.(*SortList).Items
			var values []string
			for _, it := range items {
				values = append(values, it.Value)
			}
			return saidLabels(values, items), true
		},
		input: inputSortList, drawTextInput: textSortList,
		label: func(*renderer, *Node) (labelMode, bool) { return labelGroup, true },
		css:   sortlistCSS, js: sortlistJS,
	})
}

// uniqueItems zgłasza powtórzone wartości <item> i zwraca zbiór wartości.
func uniqueItems(p *parser, n *Node) map[string]bool {
	seen := map[string]bool{}
	for _, it := range n.Children {
		v := it.attrs["value"].Raw
		if seen[v] {
			p.fail(it.Line, CodeConflict, "<item> value %q is repeated", v)
		}
		seen[v] = true
	}
	return seen
}

// changed woła procedurę onchange elementu, który przyjmuje zmiany własnym zdarzeniem.
func (rt *Runtime) changed(n *Node) {
	if h, ok := n.attrs["onchange"]; ok {
		rt.method(h.Raw).Call(nil)
	}
}

// listMove to prośba strony: co zrobić z zaznaczonymi pozycjami. Pozycje podaje wartościami, nie numerami,
// bo program mógł zmienić listę, zanim strona się o tym dowiedziała.
type listMove struct {
	Op     string   `json:"op"` // up | down | place | add | remove
	Items  []string `json:"items"`
	Before *string  `json:"before"` // place: przed którą pozycję; bez niej na koniec

	marked map[string]bool
}

// readMove czyta prośbę i zostawia w niej tylko pozycje, które użytkownik może przesuwać.
func readMove(arg string, items []Item) (listMove, bool) {
	var m listMove
	if json.Unmarshal([]byte(arg), &m) != nil {
		return m, false
	}
	asked := map[string]bool{}
	for _, v := range m.Items {
		asked[v] = true
	}
	m.marked = map[string]bool{}
	for _, it := range items {
		if asked[it.Value] && !it.Disabled {
			m.marked[it.Value] = true
		}
	}
	return m, len(m.marked) > 0
}

// rearrange zwraca listę po przesunięciu. Pozycje wyłączone stoją dokładnie tam, gdzie stały, a pozostałe
// układają się na wolnych miejscach. Nic nie ginie ani nie dochodzi, także przy powtórzonych wartościach.
func rearrange(list []Item, m listMove) ([]Item, bool) {
	var free []Item
	cut, found := 0, false // przed którą z ruchomych pozycji wstawić
	for _, it := range list {
		found = found || m.Before != nil && it.Value == *m.Before
		if !it.Disabled {
			free = append(free, it)
			if !found {
				cut++
			}
		}
	}
	in := func(i int) bool { return m.marked[free[i].Value] }
	switch m.Op {
	case "up":
		for i := 1; i < len(free); i++ {
			if in(i) && !in(i-1) {
				free[i-1], free[i] = free[i], free[i-1]
			}
		}
	case "down":
		for i := len(free) - 2; i >= 0; i-- {
			if in(i) && !in(i+1) {
				free[i+1], free[i] = free[i], free[i+1]
			}
		}
	case "place":
		var head, moved, tail []Item
		for i, it := range free {
			switch {
			case in(i):
				moved = append(moved, it)
			case i < cut:
				head = append(head, it)
			default:
				tail = append(tail, it)
			}
		}
		free = append(append(head, moved...), tail...)
	}
	out, changed := append([]Item(nil), list...), false
	for i, it := range list {
		if !it.Disabled {
			out[i], free = free[0], free[1:]
			changed = changed || out[i] != it
		}
	}
	return out, changed
}

func inputSortList(r *renderer, ct control) {
	items := staticItems(ct.n)
	if rt, ok := r.st.(*Runtime); ok {
		items = rt.bound[ct.n.Key].ext.(*SortList).Items
	}
	usable := ct.enabled && !ct.readonly
	r.snap.clickable[ct.n.Key] = usable
	r.tag("div", a("class", "sf-sortlist"))
	r.list(ct, listBox{id: ct.id, items: items, ordered: true, usable: usable,
		name: []attr{opt("aria-label", ct.aria), when(ct.aria == "", a("aria-labelledby", ct.id+"-label")), opt("aria-describedby", ct.describedBy())}})
	if usable {
		r.tag("div", a("class", "sf-list-tools"))
		r.listButton(ct.id, "up", "up", "move-up")
		r.listButton(ct.id, "down", "down", "move-down")
		r.end("div")
	}
	r.end("div")
}

// listBox to jedna lista pozycji: cała kontrolka <sortlist> albo jeden z paneli <transfer>.
type listBox struct {
	id      string
	side    string // "chosen" albo "available" w <transfer>
	items   []Item
	ordered bool // użytkownik układa kolejność
	usable  bool
	invalid bool
	name    []attr
}

// list rysuje listę. Kursor stoi na liście, a wskazaną pozycję podaje aria-activedescendant; zaznaczenie jest
// sprawą strony, program dowiaduje się dopiero o przesunięciu.
func (r *renderer) list(ct control, l listBox) {
	r.tag("ul", with(l.name, a("class", "sf-list"), a("id", l.id), a("role", "listbox"), a("aria-multiselectable", "true"),
		when(ct.enabled, a("tabindex", "0")), when(!ct.enabled, a("aria-disabled", "true")), when(l.invalid, a("aria-invalid", "true")),
		a("data-sf-list", ct.n.Key), opt("data-sf-side", l.side), on("data-sf-ordered", l.ordered), on("data-sf-movable", l.usable))...)
	r.b.WriteString("\n")
	for i, it := range l.items {
		r.tag("li", a("id", fmt.Sprintf("%s-%d", l.id, i)), a("role", "option"), a("aria-selected", "false"),
			a("data-sf-item", it.Value), when(it.Disabled, a("aria-disabled", "true")))
		if l.usable {
			r.b.WriteString(`<span class="sf-grip" aria-hidden="true"></span>`)
		}
		r.tag("span")
		if strings.TrimSpace(it.Caption) == "" {
			r.esc(it.Value)
		} else {
			r.esc(it.Caption)
		}
		if it.Hint != "" {
			r.b.WriteString(` <span class="sf-item-hint">`)
			r.esc(it.Hint)
			r.b.WriteString(`</span>`)
		}
		r.b.WriteString("</span></li>\n")
	}
	r.end("ul")
}

// listButton działa na pozycjach zaznaczonych na liście o podanym identyfikatorze.
func (r *renderer) listButton(list, op, icon, message string) {
	text := r.st.loc().msg(message)
	r.tag("button", a("type", "button"), a("class", "sf-button sf-icon"), a("id", list+"-"+op), a("data-sf-for", list), a("data-sf-op", op),
		a("title", text), a("aria-label", text))
	r.icon(icon)
	r.end("button")
}

// textSortList: pozycje w ramce, ponumerowane w bieżącej kolejności.
func textSortList(t *texter, ct control, w int, c textCtx) block {
	items := staticItems(ct.n)
	if rt, ok := t.st.(*Runtime); ok {
		items = rt.bound[ct.n.Key].ext.(*SortList).Items
	}
	var lines block
	wide := chars(15) // jak pole listy na stronie: szersze tylko dla dłuższych pozycji
	for i, it := range items {
		line := strconv.Itoa(i+1) + ". " + it.Caption
		lines, wide = append(lines, line), max(wide, cells(line)+4)
	}
	return t.frame(lines, min(w, wide), "", !ct.enabled)
}
