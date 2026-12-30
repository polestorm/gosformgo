package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strings"
)

//go:embed assets/stages.css
var stagesCSS string

// Stages is the program side of <stages>: where a record stands in its process. Value is the value of the
// current stage; the stages before it are shown as done. An empty Value means that nothing has started yet.
// A disabled item is a stage this record skips, and the hint of an item can say who finished it and when.
type Stages struct {
	Value string
	Control
}

func init() {
	register("stages", &element{
		category: "records",
		doc:      "The stages of a process with the current one marked, such as Draft, Review, Approved.",
		docs: map[string]string{
			"value":  "The value of the current stage.",
			"source": "The name of the list of stages the program supplies, instead of items written in the file.",
			"tone":   "The meaning of the current stage: neutral, info, success, warning or danger; the theme gives the colour.",
		},
		asserts: []AssertInfo{
			{Test: `not(@source and item)`, Code: CodeConflict, Message: `items come either from "source" or from <item> elements, not both`},
			{Test: `@source or item`, Code: CodeMissingAttribute, Message: `needs <item> elements or a "source"`},
			{Test: `count(item) = count(distinct-values(item/string(@value)))`, Code: CodeConflict, Message: `<item> value is repeated`},
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{"name": required(name), "caption": textRef, "value": textLit,
			"source": {kind: kindSource}, "tone": textRef}),
		children: []string{"item"},
		flow:     true, leaf: true, css: stagesCSS,
		check: func(p *parser, n *Node) {
			checkItems(p, n)
			seen := uniqueItems(p, n)
			if v, ok := n.attrs["value"]; ok && len(seen) > 0 && !seen[v.Raw] {
				p.fail(n.Line, CodeBadValue, "value=%q: not among the items", v.Raw)
			}
			if v, ok := n.attrs["tone"]; ok && !v.Ref && !slices.Contains(tones, v.Raw) {
				p.fail(n.Line, CodeBadValue, "tone=%q: expected one of %s", v.Raw, strings.Join(tones, ", "))
			}
		},
		goType: reflect.TypeFor[Stages](),
		bind: func(field any) *binding {
			p := field.(*Stages)
			return &binding{ctl: &p.Control, text: &p.Value, ext: p, get: func(*Node, locale) string { return p.Value }}
		},
		init: func(b *binding, n *Node, s staticState) {
			if v, ok := s.textProp(n, "value"); ok {
				*b.text = v
			}
		},
		preview: func(p *previewer, n *Node) any {
			if _, ok := n.attrs["source"]; ok {
				return &Stages{Value: "2"} // the second of the sample items
			}
			return &Stages{}
		},
		render: renderStages, drawText: textStages,
	})
}

func renderStages(r *renderer, n *Node, c ctx) {
	label, hasLabel := r.st.textProp(n, "caption")
	r.tag("div", a("class", "sf-stages"), a("data-sf-node", n.Key), on("hidden", !r.st.boolProp(n, "visible", true)))
	if hasLabel {
		r.partLabel(n, label)
	}
	r.stageList(n, r.st.items(n), r.text(n, "value"), r.text(n, "tone"), hasLabel)
	r.end("div")
}

// stageList draws the stages with the current one (value); finished ones with a mark, skipped ones struck out.
// Shared by <stages> and <lifecycle>; labelled: above the list stands the caption of the element with the
// identifier <id>-label.
func (r *renderer) stageList(n *Node, items []Item, value, tone string, labelled bool) {
	now := slices.IndexFunc(items, func(it Item) bool { return it.Value == value && value != "" })
	r.tag("ol", a("id", r.id(n)), when(labelled, a("aria-labelledby", r.id(n)+"-label")), when(!labelled, a("aria-label", r.message("stages"))))
	r.b.WriteString("\n")
	for i, it := range items {
		class, state, current := "sf-stage", "", false
		switch {
		case i == now:
			class, current = class+" sf-stage-now", true
			// The meaning concerns the stage the record stands at; the theme chooses the colour, as in a note.
			if slices.Contains(tones, tone) {
				class += " sf-tone-" + tone
			}
		case it.Disabled:
			class, state = class+" sf-stage-skipped", "stage-skipped"
		case i < now:
			class, state = class+" sf-stage-done", "stage-done"
		}
		if i < now {
			class += " sf-stage-past"
		}
		r.tag("li", a("class", class), when(current, a("aria-current", "step")))
		r.tag("span", a("class", "sf-stage-name"))
		r.esc(it.Caption)
		r.end("span")
		if state != "" {
			r.tag("span", a("class", "sf-hidden-text")) // the tick and the dash are only for the eyes
			r.esc(" (" + r.message(state) + ")")
			r.end("span")
		}
		if it.Hint != "" {
			r.tag("span", a("class", "sf-stage-hint"))
			r.esc(it.Hint)
			r.end("span")
		}
		r.end("li")
	}
	r.end("ol")
}

// textStages: stages in a line, the current one in brackets, finished ones with a mark, skipped ones in tildes.
func textStages(t *texter, n *Node, w int, c textCtx) block {
	return t.partLabel(n, "caption", w, t.stagePath(t.st.items(n), t.text(n, "value"), w))
}

// stagePath draws the stages as text; shared by <stages> and <lifecycle>.
func (t *texter) stagePath(items []Item, value string, w int) block {
	now := slices.IndexFunc(items, func(it Item) bool { return it.Value == value && value != "" })
	var pieces []string
	for i, it := range items {
		label := it.Caption
		switch {
		case i == now:
			label = t.g.stageOpen + label + t.g.stageShut
		case it.Disabled:
			label = "~" + label + "~"
		case i < now:
			label = t.g.done + label
		}
		if i < len(items)-1 {
			label += strings.TrimRight(t.g.path, " ")
		}
		pieces = append(pieces, label)
	}
	return t.inline(pieces, w, 1)
}
