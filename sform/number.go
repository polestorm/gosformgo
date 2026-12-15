package sform

import "reflect"

// Number is the program side of <number>. The value is the text as entered; its numeric type is undecided.
type Number struct {
	Value string
	Control
}

func init() {
	num := attrSpec{kind: kindNumber, ref: true}
	register("number", &element{
		attrs: attrs(valueControl, map[string]attrSpec{"value": num, "min": num, "max": num, "decimals": intLit}),
		flow:  true, control: true, leaf: true,
		goType: reflect.TypeFor[Number](),
		bind: func(field any) *binding {
			p := field.(*Number)
			return &binding{ctl: &p.Control, text: &p.Value}
		},
		init:  initText,
		input: inputNumber,
	})
}

func inputNumber(r *renderer, ct control) {
	n := ct.n
	r.tag("input", with(r.common(ct), on("readonly", ct.readonly), a("type", "text"),
		a("inputmode", "decimal"), a("class", "sf-input sf-number"), opt("value", ct.value),
		opt("data-min", r.text(n, "min")), opt("data-max", r.text(n, "max")), opt("data-decimals", r.lit(n, "decimals")))...)
	r.b.WriteString("\n")
}
