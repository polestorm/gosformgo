package sform

import "reflect"

// Check is the program side of <check>.
type Check struct {
	Value bool
	Control
}

func init() {
	register("check", &element{
		attrs: attrs(valueControl, map[string]attrSpec{"value": boolRef}),
		flow:  true, control: true, leaf: true, boolValue: true,
		goType: reflect.TypeFor[Check](),
		bind: func(field any) *binding {
			p := field.(*Check)
			return &binding{ctl: &p.Control, check: &p.Value}
		},
		init:  initBool,
		input: inputCheck,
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
	r.esc(r.text(ct.n, "label"))
	r.end("label")
}
