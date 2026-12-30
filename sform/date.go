package sform

import (
	"reflect"
	"strconv"
	"time"
)

// Date is the program side of <date>. The zero Value means an empty field. Only the calendar date counts,
// unless the element has as="datetime" (date and time to the minute) or as="time" (the time of day alone,
// on the zero date).
type Date struct {
	Value time.Time
	Control
}

func init() {
	date := attrSpec{kind: kindDate, ref: true}
	register("date", &element{
		category: "fields",
		defaults: map[string]string{"as": "date"},
		doc:      "A date field, or a date with a time, or a time.",
		docs: map[string]string{
			"value":       "The date the field has when the form opens, in ISO 8601 (2027-01-15).",
			"as":          "What the field holds.",
			"as=date":     "A date.",
			"as=datetime": "A date with a time, to the minute.",
			"as=time":     "A time of day, to the minute.",
			"min":         "The earliest date allowed, in ISO 8601.",
			"max":         "The latest date allowed, in ISO 8601.",
			"step":        "The step of the time in minutes.",
		},
		asserts: []AssertInfo{
			{Test: `not(@step) or string(@as) = ('datetime', 'time')`, Code: CodeConflict, Message: `step needs as="datetime" or as="time"`},
			{Test: `not(string(@as) = ('datetime', 'time') and @precision)`, Code: CodeConflict, Message: `a date with a time cannot have "precision"`},
			{Test: `not(string(@as) = 'time' and (@min or @max))`, Code: CodeConflict, Message: `<date as="time"> cannot have "min" or "max"`},
			{Test: `not(string(@as) = ('datetime', 'time') and @value and not(starts-with(string(@value), '{')))`, Code: CodeConflict, Message: `a date with a time takes its value from the program`},
			{Test: `not(@duedays and (string(@as) = 'time' or @precision))`, Code: CodeConflict, Message: `duedays needs a day: not with as="time" nor with "precision"`},
		},
		attrs: attrs(valueControl, map[string]attrSpec{
			"value": date, "min": date, "max": date, "precision": enum("day", "month", "year"),
			"as": enum("date", "datetime", "time"), "step": intLit, // step: how many minutes apart to suggest
			"duedays": intLit, // deadline: how many days before it to warn (due.go)
		}),
		css: pickerCSS, js: pickerJS,
		flow: true, control: true, leaf: true,
		check: func(p *parser, n *Node) {
			// The limits are days, so a date with a time has them, and a time alone does not. None of them has month
			// precision.
			as := n.attrs["as"].Raw
			timed := as == "datetime" || as == "time"
			if raw, ok := n.attrs["step"]; ok {
				if step, err := strconv.Atoi(raw.Raw); !timed {
					p.fail(n.Line, CodeConflict, `step needs as="datetime" or as="time"`)
				} else if err != nil || step < 1 || step > 30 || 60%step != 0 {
					p.fail(n.Line, CodeBadValue, "step=%q: expected a number of minutes that divides an hour, from 1 to 30", raw.Raw)
				}
			}
			if timed {
				for _, key := range []string{"precision", "min", "max"} {
					if _, ok := n.attrs[key]; ok && (as == "time" || key == "precision") {
						p.fail(n.Line, CodeConflict, "<date as=%q> cannot have %q", as, key)
					}
				}
				if v, ok := n.attrs["value"]; ok && !v.Ref {
					p.fail(n.Line, CodeConflict, "<date as=%q> takes its value from the program", as)
				}
			}
			if _, ok := n.attrs["duedays"]; ok && (as == "time" || n.attrs["precision"].Raw != "") {
				p.fail(n.Line, CodeConflict, `duedays needs a day: not with as="time" nor with "precision"`)
			}
		},
		goType: reflect.TypeFor[Date](),
		bind:   bindDate,
		init: func(b *binding, n *Node, s staticState) {
			raw, _ := s.textProp(n, "value")
			b.ext.(*Date).Value, _ = readDate(raw, n)
		},
		input: inputDate, drawTextInput: textDate,
		problem: problemDate,
		said: func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
			value := b.get(n, rt.locale())
			if t := b.ext.(*Date).Value; n.attrs["as"].Raw != "time" && n.attrs["precision"].Raw == "" && !t.IsZero() {
				return SnapshotField{value, rt.locale().date(t)}, true
			}
			return SnapshotField{value, value}, true
		},
		cell: &cellCodec{
			typ: reflect.TypeFor[time.Time](), goName: "time.Time",
			show: func(v reflect.Value, n *Node, loc locale) string { return showDate(v.Interface().(time.Time), n) },
			read: func(raw string, n *Node, _ locale) (reflect.Value, bool) {
				t, ok := readDate(raw, n)
				return reflect.ValueOf(t), ok
			},
		},
	})
}

// dateLayout is the form in which the page and the program exchange a date: ISO, with month precision without the
// day.
func dateLayout(n *Node) string {
	switch n.attrs["as"].Raw {
	case "datetime":
		return "2006-01-02T15:04"
	case "time":
		return "15:04"
	}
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
	if err != nil && n.attrs["as"].Raw != "" && len(raw) > 16 {
		// The browser adds seconds when the value had them; we count to the minute.
		t, err = time.ParseInLocation(dateLayout(n), raw[:len(dateLayout(n))], time.Local)
	}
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
			return false, true // the browser will not send a bad date; anything else returns to the program's state
		}
		p.Value = t
		return true, false
	}
	return &binding{ctl: &p.Control, ext: p, get: get, set: set}
}

// problemDate compares dates as ISO text: with month precision the month of the limit counts, and a date with a time
// fits within a limit for the whole of its day.
func problemDate(rt *Runtime, n *Node, value string) string {
	less := func(a, b string) bool {
		size := min(len(a), len(b))
		return a[:size] < b[:size]
	}
	return rt.limits(n, value, "min-date", "max-date", less, func(lim string) string {
		t, err := time.Parse("2006-01-02", lim)
		if err != nil {
			return lim
		}
		return rt.locale().date(t)
	})
}

func inputDate(r *renderer, ct control) {
	n := ct.n
	note, tone := r.due(n, ct.value)
	ct.unit = note != "" // the deadline text stands after the field like a unit and a screen reader reads it with the field
	typ, low, high := "date", r.text(n, "min"), r.text(n, "max")
	switch {
	case r.lit(n, "as") == "datetime":
		typ = "datetime-local"
		if low != "" {
			low += "T00:00"
		}
		if high != "" {
			high += "T23:59"
		}
	case r.lit(n, "as") == "time":
		typ = "time"
	case r.lit(n, "precision") == "month":
		typ = "month"
	}
	step := ""
	if minutes, _ := strconv.Atoi(r.lit(n, "step")); minutes > 0 {
		step = strconv.Itoa(minutes * 60) // the browser counts in seconds
	}
	icon := "date"
	if typ == "time" {
		icon = "time"
	}
	r.pickerBox(ct.id, icon, ct.enabled && !ct.readonly, func() {
		r.tag("input", with(r.common(ct), on("readonly", ct.readonly), a("type", typ),
			a("class", "sf-input sf-date"), opt("value", ct.value), opt("min", low), opt("max", high), opt("step", step))...)
	})
	if note != "" {
		r.b.WriteString(" ")
		r.tag("span", a("class", "sf-due sf-tone-"+tone), a("id", ct.id+"-unit"))
		r.esc(note)
		r.end("span")
	}
	r.b.WriteString("\n")
}

// textDate: a field with a calendar (or clock) marker at the right edge.
func textDate(t *texter, ct control, w int, c textCtx) block {
	n, size, mark := ct.n, chars(9), t.g.date
	switch n.attrs["as"].Raw {
	case "datetime":
		size = chars(12)
	case "time":
		size, mark = chars(5), t.g.time
	}
	room := w
	if n.attrs["width"].Raw == "" && !c.fill {
		w = min(size, w)
	}
	out := t.box(ct, ct.value, w, false, mark)
	if note, _ := t.due(n, ct.value); note != "" && cells(out)+1+cells(note) <= room {
		out += " " + note
	}
	return block{out}
}
