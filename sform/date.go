package sform

import (
	"reflect"
	"time"
)

// Date is the program side of <date>. The zero Value means an empty field; only the calendar date counts.
type Date struct {
	Value time.Time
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
		bind:   bindDate,
		init: func(b *binding, n *Node, s staticState) {
			raw, _ := s.textProp(n, "value")
			b.ext.(*Date).Value, _ = readDate(raw, n)
		},
		input: inputDate,
		cell: &cellCodec{
			typ: reflect.TypeFor[time.Time](), goName: "time.Time",
			show: func(v reflect.Value, n *Node, loc locale) string { return showDate(v.Interface().(time.Time), n) },
			read: func(raw string, n *Node) (reflect.Value, bool) {
				t, ok := readDate(raw, n)
				return reflect.ValueOf(t), ok
			},
		},
	})
}

// dateLayout to zapis, którym strona i program wymieniają datę: ISO, przy precyzji miesiąca bez dnia.
func dateLayout(n *Node) string {
	if n.attrs["precision"].Raw == "month" {
		return "2006-01"
	}
	return "2006-01-02"
}

func showDate(t time.Time, n *Node) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(dateLayout(n))
}

func readDate(raw string, n *Node) (time.Time, bool) {
	if raw == "" {
		return time.Time{}, true
	}
	t, err := time.ParseInLocation(dateLayout(n), raw, time.Local)
	return t, err == nil
}

func bindDate(field any) *binding {
	p := field.(*Date)
	get := func(n *Node, loc locale) string { return showDate(p.Value, n) }
	set := func(n *Node, raw string, loc locale) (changed, redraw bool) {
		if raw == get(n, loc) {
			return false, false
		}
		t, ok := readDate(raw, n)
		if !ok {
			return false, true // przeglądarka nie przyśle złej daty; cokolwiek innego wraca do stanu programu
		}
		p.Value = t
		return true, false
	}
	return &binding{ctl: &p.Control, ext: p, get: get, set: set}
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
