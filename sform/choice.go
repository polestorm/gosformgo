package sform

import (
	"reflect"
	"strconv"
)

// Choice is the program side of <choice>. The value is the value of the chosen item, or empty.
type Choice struct {
	Value string
	Control
}

func init() {
	register("choice", &element{
		attrs: attrs(valueControl, map[string]attrSpec{
			"value": textRef, "as": enum("dropdown", "radio", "list"), "source": {kind: kindSource},
		}),
		children: []string{"item"},
		flow:     true, control: true, leaf: true,
		check:  checkChoice,
		goType: reflect.TypeFor[Choice](),
		bind: func(field any) *binding {
			p := field.(*Choice)
			return &binding{ctl: &p.Control, text: &p.Value}
		},
		init: initText,
		// Pozycję spoza listy odrzuca program; pusta wartość znaczy „nic nie wybrano”.
		valid: func(rt *Runtime, n *Node, value string) bool { return value == "" || hasItem(rt.items(n), value) },
		input: inputChoice,
		label: func(r *renderer, n *Node) (labelMode, bool) {
			if r.lit(n, "as") == "radio" {
				return labelGroup, false
			}
			return labelFor, false
		},
	})
	register("item", &element{attrs: map[string]attrSpec{"value": required(textLit), "label": textLit, "enabled": boolLit, "hint": textLit}})
}

func checkChoice(p *parser, n *Node) {
	_, fromProgram := n.attrs["source"]
	switch {
	case fromProgram && len(n.Children) > 0:
		p.fail(n.Line, CodeConflict, "<choice> takes its items either from \"source\" or from <item> elements, not both")
	case !fromProgram && len(n.Children) == 0:
		p.fail(n.Line, CodeMissingAttribute, "<choice> needs <item> elements or a \"source\"")
	}
	seen := map[string]bool{}
	for _, it := range n.Children {
		v := it.attrs["value"].Raw
		if seen[v] {
			p.fail(it.Line, CodeConflict, "<item> value %q is repeated", v)
		}
		seen[v] = true
	}
	if v, ok := n.attrs["value"]; ok && !v.Ref && len(seen) > 0 && !seen[v.Raw] {
		p.fail(n.Line, CodeBadValue, "value=%q: not among the items", v.Raw)
	}
}

func hasItem(items []Item, value string) bool {
	for _, it := range items {
		if it.Value == value {
			return !it.Disabled // pozycji wyłączonej strona nie może wybrać
		}
	}
	return false
}

func inputChoice(r *renderer, ct control) {
	n := ct.n
	value := ct.value
	items := r.st.items(n)
	as := r.lit(n, "as")
	if as == "radio" {
		_, hasLabel := r.st.textProp(n, "label")
		r.tag("div", a("class", "sf-radios"), a("id", ct.id), a("role", "radiogroup"),
			when(hasLabel, a("aria-labelledby", ct.id+"-label")), opt("aria-label", ct.aria),
			opt("aria-describedby", ct.describedBy()))
		r.b.WriteString("\n")
		for i, it := range items {
			r.tag("label", a("class", "sf-check"))
			r.tag("input", a("type", "radio"), a("id", ct.id+"-"+strconv.Itoa(i)), a("name", ct.key),
				when(ct.named, a("data-sf-value", ct.key)), a("value", it.Value),
				on("checked", it.Value == value), on("required", r.lit(n, "required") == "true"),
				on("disabled", ct.readonly || !ct.enabled || it.Disabled), opt("data-update", r.lit(n, "update")))
			r.b.WriteString(" ")
			r.esc(it.Label)
			if it.Hint != "" {
				r.b.WriteString(` <span class="sf-item-hint">`)
				r.esc(it.Hint)
				r.b.WriteString(`</span>`)
			}
			r.end("label")
		}
		r.end("div")
		return
	}
	// Lista nie zna „tylko do odczytu”, więc taki stan oddaje wyłączenie.
	at := with(r.common(ct), a("class", "sf-input sf-select"), on("disabled", ct.enabled && ct.readonly))
	if as == "list" {
		at = append(at, a("size", strconv.Itoa(min(max(len(items), 2), 6))))
	}
	r.tag("select", at...)
	r.b.WriteString("\n")
	if as != "list" && value == "" {
		// Bez wybranej wartości lista rozwijana zaczyna od pustej pozycji, a nie od pierwszej z listy.
		r.tag("option", a("value", ""))
		r.end("option")
	}
	for _, it := range items {
		r.tag("option", a("value", it.Value), on("selected", it.Value == value), on("disabled", it.Disabled))
		r.esc(it.Label)
		if it.Hint != "" {
			r.esc(" (" + it.Hint + ")") // pozycja listy rozwijanej nie ma miejsca na osobny element
		}
		r.end("option")
	}
	r.end("select")
}
