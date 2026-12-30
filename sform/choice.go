package sform

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Choice is the program side of <choice>. The value is the value of the chosen item, or empty.
type Choice struct {
	Value string
	// Values holds the chosen items of a <choice multiple="true">, in the order of the list.
	Values []string
	Control
}

func init() {
	register("choice", &element{
		category: "fields",
		defaults: map[string]string{"as": "dropdown"},
		doc:      "A choice from a list of items written in the file or supplied by the program.",
		docs: map[string]string{
			"value":       "The value of the item chosen when the form opens.",
			"as":          "How the user sees the items.",
			"as=dropdown": "A list that opens from the field.",
			"as=radio":    "All the items at once, one to pick.",
			"as=list":     "A list box showing several items.",
			"as=slider":   "Points on a scale, for an ordered list.",
			"vertical":    "Whether the items or the slider stand upright instead of in a row.",
		},
		asserts: []AssertInfo{
			{Test: `not(@source and item)`, Code: CodeConflict, Message: `items come either from "source" or from <item> elements, not both`},
			{Test: `@source or item`, Code: CodeMissingAttribute, Message: `needs <item> elements or a "source"`},
			{Test: `not(string(@multiple) = 'true' and (@as or @value or @required))`, Code: CodeConflict, Message: `<choice multiple="true"> cannot have "as", "value" or "required"`},
			{Test: `not((@vertical or @ticks) and not(string(@as) = 'slider'))`, Code: CodeConflict, Message: `vertical and ticks need as="slider"`},
			{Test: `not(string(@as) = 'slider' and item and (count(item) lt 2 or count(item) gt 12))`, Code: CodeConflict, Message: `as="slider" needs 2 to 12 items`},
			{Test: `not(string(@as) = 'slider' and item[string(@enabled) = 'false'])`, Code: CodeConflict, Message: `as="slider" cannot have a disabled item`},
			{Test: `count(item) = count(distinct-values(item/string(@value)))`, Code: CodeConflict, Message: `<item> value is repeated`},
		},
		attrs: attrs(valueControl, sliderAttrs, map[string]attrSpec{
			"value": textRef, "as": enum("dropdown", "radio", "list", "slider"), "source": {kind: kindSource}, "multiple": boolLit,
		}),
		children: []string{"item"},
		flow:     true, control: true, leaf: true,
		css: sliderCSS, js: sliderJS, // the slider is shared with <number>
		check:  checkChoice,
		goType: reflect.TypeFor[Choice](),
		bind: func(field any) *binding {
			p := field.(*Choice)
			get := func(n *Node, loc locale) string {
				if n.attrs["multiple"].Raw == "true" {
					return strings.Join(p.Values, "\n")
				}
				return p.Value
			}
			return &binding{ctl: &p.Control, text: &p.Value, ext: p, get: get}
		},
		init:   initText,
		accept: acceptChoice,
		said: func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
			p := b.ext.(*Choice)
			if n.attrs["multiple"].Raw == "true" {
				return saidLabels(p.Values, rt.items(n)), true
			}
			if p.Value == "" {
				return SnapshotField{}, true
			}
			return saidLabels([]string{p.Value}, rt.items(n)), true
		},
		// An item outside the list is rejected by the program; an empty value means "nothing chosen".
		valid: func(rt *Runtime, n *Node, value string) bool { return value == "" || hasItem(rt.items(n), value) },
		input: inputChoice, drawTextInput: textChoice,
		title: func(rt *Runtime, n *Node, value string) string {
			for _, it := range rt.items(n) {
				if it.Value == value {
					return it.Caption
				}
			}
			return value // a value outside the list is shown as it is
		},
		label: func(r *renderer, n *Node) (labelMode, bool) {
			if r.lit(n, "as") == "radio" || r.lit(n, "multiple") == "true" {
				return labelGroup, false
			}
			return labelFor, r.lit(n, "vertical") == "true"
		},
	})
	register("item", &element{attrs: map[string]attrSpec{"value": required(textLit), "caption": textLit, "enabled": boolLit, "hint": textLit},
		doc: "One item of a list written in the file, such as an option of a choice.",
		docs: map[string]string{
			"value":   "The value the program gets when the user chooses the item.",
			"caption": "The text the user sees; the value when not given.",
			"enabled": "Whether the user can choose the item.",
		}})
}

// checkItems: the items are either in the file or from the program.
func checkItems(p *parser, n *Node) {
	_, fromProgram := n.attrs["source"]
	switch {
	case fromProgram && len(n.Children) > 0:
		p.fail(n.Line, CodeConflict, "<%s> takes its items either from \"source\" or from <item> elements, not both", n.Kind)
	case !fromProgram && len(n.Children) == 0:
		p.fail(n.Line, CodeMissingAttribute, "<%s> needs <item> elements or a \"source\"", n.Kind)
	}
}

func checkChoice(p *parser, n *Node) {
	checkItems(p, n)
	checkChoiceSlider(p, n)
	if n.attrs["multiple"].Raw == "true" {
		// A list with check boxes has one look, and its value (a list) comes from the program.
		for _, key := range []string{"as", "value", "required"} {
			if _, ok := n.attrs[key]; ok {
				p.fail(n.Line, CodeConflict, "<choice multiple=\"true\"> cannot have %q", key)
			}
		}
	}
	seen := uniqueItems(p, n)
	if v, ok := n.attrs["value"]; ok && !v.Ref && len(seen) > 0 && !seen[v.Raw] {
		p.fail(n.Line, CodeBadValue, "value=%q: not among the items", v.Raw)
	}
}

func hasItem(items []Item, value string) bool {
	for _, it := range items {
		if it.Value == value {
			return !it.Disabled // the page cannot choose a disabled item
		}
	}
	return false
}

// acceptChoice accepts a choice from the page: one item or, with multiple, a list of items in lines.
// The page cannot choose items outside the list or disabled items.
func acceptChoice(rt *Runtime, n *Node, b *binding, values map[string]any, seen *snapshot, touched map[string]bool) []change {
	val, ok := values[n.Key].(string)
	if !ok || !seen.editable[n.Key] {
		return nil
	}
	p := b.ext.(*Choice)
	if n.attrs["multiple"].Raw != "true" {
		if p.Value == val || (val != "" && !hasItem(rt.items(n), val)) {
			return nil
		}
		p.Value = val
		touched[n.Key] = true
		return []change{{n: n, row: -1}}
	}
	sent := map[string]bool{}
	for _, v := range strings.Split(val, "\n") {
		sent[v] = true
	}
	var chosen []string
	for _, it := range rt.items(n) {
		// A disabled item stays as the program set it.
		if (it.Disabled && slices.Contains(p.Values, it.Value)) || (!it.Disabled && sent[it.Value]) {
			chosen = append(chosen, it.Value)
		}
	}
	if slices.Equal(chosen, p.Values) {
		return nil
	}
	p.Values = chosen
	touched[n.Key] = true
	return []change{{n: n, row: -1}}
}

// renderChecks draws the choice items as boxes: radio buttons (radio, one value) or check boxes (many values,
// data-sf-multi). The wrapper, the items and the hints are shared; the group's role and what is checked differ.
func (r *renderer) renderChecks(ct control, items []Item, radio bool, checked func(Item) bool) {
	n := ct.n
	_, hasLabel := r.st.textProp(n, "caption")
	role, kind := "group", "checkbox"
	if radio {
		role, kind = "radiogroup", "radio"
	}
	r.tag("div", a("class", "sf-radios"), a("id", ct.id), a("role", role),
		when(hasLabel, a("aria-labelledby", ct.id+"-label")), opt("aria-label", ct.aria),
		opt("aria-describedby", ct.describedBy()))
	r.b.WriteString("\n")
	for i, it := range items {
		r.tag("label", a("class", "sf-check"))
		r.tag("input", a("type", kind), a("id", ct.id+"-"+strconv.Itoa(i)), when(radio, a("name", ct.key)),
			when(ct.named, a("data-sf-value", ct.key)), when(!radio, a("data-sf-multi", "")), a("value", it.Value),
			on("checked", checked(it)), on("required", radio && r.lit(n, "required") == "true"),
			on("disabled", ct.readonly || !ct.enabled || it.Disabled), opt("data-update", r.lit(n, "update")))
		r.b.WriteString(" ")
		r.esc(it.Caption)
		r.itemHint(it)
		r.end("label")
	}
	r.end("div")
}

// itemHint writes the hint of a list item after its caption, when the item has one.
func (r *renderer) itemHint(it Item) {
	if it.Hint != "" {
		r.b.WriteString(` <span class="sf-item-hint">`)
		r.esc(it.Hint)
		r.b.WriteString(`</span>`)
	}
}

func inputChoice(r *renderer, ct control) {
	n := ct.n
	value := ct.value
	items := r.st.items(n)
	as := r.lit(n, "as")
	if r.lit(n, "multiple") == "true" {
		chosen := map[string]bool{}
		for _, v := range strings.Split(value, "\n") {
			chosen[v] = true
		}
		r.renderChecks(ct, items, false, func(it Item) bool { return chosen[it.Value] })
		return
	}
	if as == "radio" {
		r.renderChecks(ct, items, true, func(it Item) bool { return it.Value == value })
		return
	}
	if as == "slider" && r.choiceSlider(ct, items) {
		return
	}
	// A list does not know "read-only", so disabling renders that state.
	at := with(r.common(ct), a("class", "sf-input sf-select"), on("disabled", ct.enabled && ct.readonly))
	if as == "list" {
		at = append(at, a("size", strconv.Itoa(min(max(len(items), 2), 6))))
	}
	r.tag("select", at...)
	r.b.WriteString("\n")
	if as != "list" && value == "" {
		// Without a chosen value a drop-down list starts with an empty item, not with the first of the list.
		r.tag("option", a("value", ""))
		r.end("option")
	}
	for _, it := range items {
		r.tag("option", a("value", it.Value), on("selected", it.Value == value), on("disabled", it.Disabled))
		r.esc(it.Caption)
		if it.Hint != "" {
			r.esc(" (" + it.Hint + ")") // an item of a drop-down list has no room for a separate element
		}
		r.end("option")
	}
	r.end("select")
}

// textChoice: a drop-down list as a field with a marker, option buttons and a few items like words in a line,
// an open list in a frame, a slider as a track with a knob.
func textChoice(t *texter, ct control, w int, c textCtx) block {
	n := ct.n
	items := t.st.items(n)
	as := n.attrs["as"].Raw
	on := ct.enabled && !ct.readonly
	label := func(it Item) string {
		if it.Hint != "" {
			return it.Caption + " (" + it.Hint + ")"
		}
		return it.Caption
	}
	if n.attrs["multiple"].Raw == "true" || as == "radio" || as == "slider" {
		radio := n.attrs["multiple"].Raw != "true"
		chosen := map[string]bool{}
		for _, v := range strings.Split(ct.value, "\n") {
			chosen[v] = v != ""
		}
		if as == "slider" && len(items) > 1 {
			for i, it := range items {
				if chosen[it.Value] || i == 0 && ct.value == "" {
					return block{t.slider(ct, items[0].Caption, items[len(items)-1].Caption, float64(i)/float64(len(items)-1), it.Caption, w)}
				}
			}
		}
		var pieces []string
		for _, it := range items {
			pieces = append(pieces, t.mark(radio, chosen[it.Value], on && !it.Disabled)+" "+label(it))
		}
		return t.inline(pieces, w, chars(1))
	}
	if as == "list" {
		var lines []string
		for _, it := range items {
			mark := " "
			if it.Value == ct.value && ct.value != "" {
				mark = t.g.pick
			}
			lines = append(lines, mark+" "+label(it))
		}
		ct.readonly = false // a list does not know "read-only": then it is disabled
		ct.enabled = on
		return t.frame(append(block{}, lines...), w, "", !on)
	}
	shown, natural := "", 0
	for _, it := range items {
		natural = max(natural, cells(label(it)))
		if it.Value == ct.value && ct.value != "" {
			shown = label(it)
		}
	}
	fw := min(natural+cells(t.g.open)+cells(t.g.shut)+cells(t.g.drop)+2, w)
	if ct.readonly && ct.enabled {
		return block{t.fit(n, shown, w)}
	}
	return block{t.box(ct, shown, fw, false, t.g.drop)}
}
