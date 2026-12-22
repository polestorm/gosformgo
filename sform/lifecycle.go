package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strings"
)

// Element <lifecycle>: obieg zapisu (ADR 0056 pkt 2). Etapy jak w <stages> (pozycje <item> albo source), bieżący
// stan w Lifecycle.State, a pod nimi przejścia dozwolone teraz, które podaje program (Lifecycle.Moves). Reguł obiegu
// kontrolka nie zna: kliknięcie przejścia zapisuje jego wartość w Lifecycle.Chosen i woła onmove; to program
// zmienia stan, pyta o powód (Window.Ask) i dopisuje wpis do <history>.

//go:embed assets/lifecycle.css
var lifecycleCSS string

// Lifecycle is the program side of <lifecycle>: where a record stands in its process and where it may go from
// there. State is the value of the current stage; Moves are the transitions allowed now, in the order to show.
// Chosen is the value of the move the user clicked, set before onmove is called; the program then decides.
type Lifecycle struct {
	State  string
	Moves  []Move
	Chosen string
	Control
}

// Move is one transition the program allows now.
type Move struct {
	Value   string
	Caption string // the action, such as "Send for approval"
	Tone    string // success for moving on, danger for rejecting; optional
}

func init() {
	register("lifecycle", &element{
		doc: "Where a record stands in its process, with the moves the program allows now. The program decides what a move does.",
		docs: map[string]string{
			"source": "The name of the list of stages the program supplies, instead of items written in the file.",
			"onmove": "The procedure called when the user chooses a move; the program changes the state.",
		},
		asserts: []AssertInfo{
			{Test: `not(@source and item)`, Code: CodeConflict, Message: `items come either from "source" or from <item> elements, not both`},
			{Test: `@source or item`, Code: CodeMissingAttribute, Message: `needs <item> elements or a "source"`},
			{Test: `count(item) = count(distinct-values(item/string(@value)))`, Code: CodeConflict, Message: `<item> value is repeated`},
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{"name": required(name), "caption": textRef,
			"source": {kind: kindSource}, "onmove": event}),
		children: []string{"item"},
		flow:     true, leaf: true, css: lifecycleCSS,
		check: func(p *parser, n *Node) {
			checkItems(p, n)
			uniqueItems(p, n)
		},
		goType: reflect.TypeFor[Lifecycle](),
		bind:   func(field any) *binding { p := field.(*Lifecycle); return &binding{ctl: &p.Control, ext: p} },
		preview: func(_ *previewer, n *Node) any {
			l := &Lifecycle{Moves: []Move{{Value: "approve", Caption: "Approve", Tone: "success"}, {Value: "return", Caption: "Send back", Tone: "danger"}}}
			if items := staticItems(n); len(items) > 1 {
				l.State = items[1].Value
			} else {
				l.State = "2" // druga z przykładowych pozycji źródła
			}
			return l
		},
		event:  lifecycleEvent,
		render: renderLifecycle, drawText: textLifecycle,
	})
}

func lifecycleOf(st state, n *Node) *Lifecycle {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(*Lifecycle)
	}
	return &Lifecycle{}
}

// lifecycleEvent: move:<wartość> wybiera przejście, jeśli program je teraz dopuszcza.
func lifecycleEvent(rt *Runtime, n *Node, b *binding, arg string) {
	l := b.ext.(*Lifecycle)
	value, ok := strings.CutPrefix(arg, "move:")
	h, listens := n.attrs["onmove"]
	if !ok || !listens || !slices.ContainsFunc(l.Moves, func(m Move) bool { return m.Value == value }) {
		return
	}
	l.Chosen = value
	rt.call(h.Raw)
}

func renderLifecycle(r *renderer, n *Node, c ctx) {
	l := lifecycleOf(r.st, n)
	visible, enabled := r.st.boolProp(n, "visible", true), r.st.boolProp(n, "enabled", true)
	_, listens := n.attrs["onmove"]
	r.snap.clickable[n.Key] = c.shown && visible && enabled
	label, hasLabel := r.st.textProp(n, "caption")
	r.tag("div", a("class", "sf-lifecycle"), a("data-sf-node", n.Key), on("hidden", !visible), a("role", "group"),
		when(hasLabel, a("aria-labelledby", r.id(n)+"-label")), when(!hasLabel, a("aria-label", r.message("lifecycle"))))
	if hasLabel {
		r.tag("div", a("class", "sf-part-label"), a("id", r.id(n)+"-label"))
		r.esc(label)
		r.end("div")
	}
	r.stageList(n, r.st.items(n), l.State, "", hasLabel)
	if len(l.Moves) > 0 {
		r.tag("div", a("class", "sf-moves"), a("role", "group"), a("aria-label", r.message("moves")))
		for _, m := range l.Moves {
			class := "sf-button sf-move"
			if slices.Contains(tones, m.Tone) {
				class += " sf-tone-" + m.Tone
			}
			r.tag("button", a("type", "button"), a("class", class), a("data-sf-act", n.Key), a("data-sf-arg", "move:"+m.Value),
				on("disabled", !enabled || !listens))
			r.esc(m.Caption)
			r.end("button")
		}
		r.end("div")
	}
	r.end("div")
}

// textLifecycle: etapy jak w <stages>, pod nimi przejścia w nawiasach kwadratowych.
func textLifecycle(t *texter, n *Node, w int, c textCtx) block {
	l := lifecycleOf(t.st, n)
	out := t.stagePath(t.st.items(n), l.State, w)
	var moves []string
	for _, m := range l.Moves {
		moves = append(moves, "["+m.Caption+"]")
	}
	if len(moves) > 0 {
		out = append(out, t.inline(moves, w, 1)...)
	}
	return t.partLabel(n, "caption", w, out)
}
