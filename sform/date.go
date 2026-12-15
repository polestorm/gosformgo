package sform

import "reflect"

// Date is the program side of <date>. The value is an ISO date such as 2026-01-31, or empty.
type Date struct {
	Value string
	Control
}

func init() {
	date := attrSpec{kind: kindDate, ref: true}
	register("date", &element{
		attrs: attrs(valueControl, map[string]attrSpec{
			"value": date, "min": date, "max": date, "precision": enum("day", "month", "year"),
		}),
		flow: true, control: true, leaf: true,
		goType: reflect.TypeFor[Date](),
		bind: func(field any) *binding {
			p := field.(*Date)
			return &binding{ctl: &p.Control, text: &p.Value}
		},
		init:  initText,
		input: inputDate,
	})
}

func inputDate(r *renderer, ct control) {
	n := ct.n
	typ := "date"
	if r.lit(n, "precision") == "month" {
		typ = "month"
	}
	r.tag("input", with(r.common(ct), on("readonly", ct.readonly), a("type", typ),
		a("class", "sf-input sf-date"), opt("value", ct.value), opt("min", r.text(n, "min")), opt("max", r.text(n, "max")))...)
	r.b.WriteString("\n")
}
