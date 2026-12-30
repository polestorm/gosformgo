package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strings"
)

// The <lifecycle> element: the workflow of a record (ADR 0056 point 2). Stages as in <stages> (<item> entries or
// source), the current state in Lifecycle.State, and under them the transitions allowed now, which the program gives
// (Lifecycle.Moves). The control does not know the workflow rules: a click on a transition writes its value into
// Lifecycle.Chosen and calls onmove; the program changes the state, asks for a reason (Window.Ask) and adds an
// entry to <history>.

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
		category: "records",
		doc:      "Where a record stands in its process, with the moves the program allows now. The program decides what a move does.",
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
		bind:   bindExt[Lifecycle],
		preview: func(_ *previewer, n *Node) any {
			l := &Lifecycle{Moves: []Move{{Value: "approve", Caption: "Approve", Tone: "success"}, {Value: "return", Caption: "Send back", Tone: "danger"}}}
			if items := staticItems(n); len(items) > 1 {
				l.State = items[1].Value
			} else {
				l.State = "2" // the second of the sample items of the source
			}
			return l
		},
		event:  lifecycleEvent,
		render: renderLifecycle, drawText: textLifecycle,
	})
}

// lifecycleEvent: move:<value> chooses a transition, if the program allows it now.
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
	l := of[Lifecycle](r.st, n)
	_, enabled := r.clickable(n, c)
	_, listens := n.attrs["onmove"]
	hasLabel := r.partBox(n, "sf-lifecycle", "", r.message("lifecycle"))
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

// textLifecycle: stages as in <stages>, with the transitions in square brackets under them.
func textLifecycle(t *texter, n *Node, w int, c textCtx) block {
	l := of[Lifecycle](t.st, n)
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
