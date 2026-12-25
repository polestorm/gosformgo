package sform

import "reflect"

// Check is the program side of <check>.
type Check struct {
	Value bool
	Control
}

func init() {
	register("check", &element{
		category: "fields",
		doc:      "A check box: a yes or no value.",
		docs: map[string]string{
			"value": "Whether the box is checked when the form opens.",
		},
		attrs: attrs(valueControl, map[string]attrSpec{"value": boolRef}),
		flow:  true, control: true, leaf: true, boolValue: true,
		goType: reflect.TypeFor[Check](),
		bind: func(field any) *binding {
			p := field.(*Check)
			return &binding{ctl: &p.Control, check: &p.Value}
		},
		init:  initBool,
		input: inputCheck, drawTextInput: textCheck,
		// Pole zaznaczenia niesie etykietę przy sobie.
		label: func(*renderer, *Node) (labelMode, bool) { return labelOwn, false },
	})
}

func inputCheck(r *renderer, ct control) {
	// Pole zaznaczenia nie zna „tylko do odczytu”, więc taki stan oddaje wyłączenie.
	r.tag("label", a("class", "sf-check"))
	r.tag("input", with(r.common(ct), a("type", "checkbox"), on("checked", ct.checked),
		on("disabled", ct.enabled && ct.readonly))...)
	r.b.WriteString(" ")
	r.esc(r.text(ct.n, "caption"))
	r.end("label")
}

// textCheck: znacznik i etykieta; „tylko do odczytu” wygląda jak wyłączone, jak na stronie.
func textCheck(t *texter, ct control, w int, c textCtx) block {
	label := t.text(ct.n, "caption")
	if label != "" && ct.n.attrs["required"].Raw == "true" {
		label += " *"
	}
	mark := t.mark(false, ct.checked, ct.enabled && !ct.readonly)
	if label == "" {
		return block{mark}
	}
	lw := max(min(cells(label), w-cells(mark)-1), 1)
	return t.side([]block{{mark}, wrap(label, lw)}, []int{cells(mark), lw}, 1)
}
