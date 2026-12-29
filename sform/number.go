package sform

import (
	_ "embed"
	"reflect"
	"strconv"
	"strings"
)

//go:embed assets/number.css
var numberCSS string

//go:embed assets/number.js
var numberJS string

// Number is the program side of <number>. Value is exact (see Decimal). An empty field has Empty set and a
// zero Value; setting a non-zero Value is enough to show it, and Clear empties the field again. To show a
// plain 0, set Value to zero and Empty to false.
type Number struct {
	Value Decimal
	Empty bool
	Control

	// Tekst, którego nie dało się odczytać: zostaje w polu, dopóki program nie zmieni wartości.
	raw     string
	rawAt   Decimal
	invalid bool
}

// Clear empties the field.
func (n *Number) Clear() { n.Value, n.Empty = Decimal{}, true }

func init() {
	num := attrSpec{kind: kindNumber, ref: true}
	register("number", &element{
		category: "fields",
		defaults: map[string]string{"as": "field"},
		doc:      "A number field: an amount, a quantity or any decimal number.",
		docs: map[string]string{
			"value":           "The number the field has when the form opens, written with a dot.",
			"as":              "How the user gives the number.",
			"as=field":        "Typed in a field.",
			"as=spinner":      "Typed, or changed step by step with up and down arrows.",
			"as=slider":       "Chosen on a scale; needs min and max.",
			"format":          "What the number means; it decides how it is written in the user's language.",
			"format=money":    "An amount of money, with two decimals and grouped thousands.",
			"format=quantity": "A quantity, with grouped thousands.",
			"min":             "The smallest value allowed.",
			"max":             "The largest value allowed.",
			"step":            "The step of the arrows or the slider; 1 when not given.",
			"ticks":           "On a slider, a mark with its number every this many units.",
			"unit":            "The unit shown after the number, such as kg or %.",
		},
		asserts: []AssertInfo{
			{Test: `not(@step) or string(@as) = ('spinner', 'slider')`, Code: CodeConflict, Message: `step needs as="spinner" or as="slider"`},
			{Test: `not((@vertical or @ticks) and not(string(@as) = 'slider'))`, Code: CodeConflict, Message: `vertical and ticks need as="slider"`},
			{Test: `not(string(@as) = 'slider' and not(@min and @max))`, Code: CodeMissingAttribute, Message: `as="slider" needs "min" and "max"`},
		},
		attrs: attrs(valueControl, sliderAttrs, map[string]attrSpec{"value": num, "min": num, "max": num, "decimals": intUpTo(maxPlaces), "unit": textRef,
			"format": enum("money", "quantity"), // czym jest liczba; zapis wynika z tego i z języka
			"as":     enum("field", "spinner", "slider"), "step": {kind: kindNumber}, "ticks": {kind: kindNumber}}),
		flow: true, control: true, leaf: true,
		css: numberCSS, js: numberJS,
		check: func(p *parser, n *Node) {
			checkNumberSlider(p, n)
			raw, ok := n.attrs["step"]
			if !ok {
				return
			}
			if n.attrs["as"].Raw != "spinner" && !isSlider(n) {
				p.fail(n.Line, CodeConflict, `step needs as="spinner" or as="slider"`)
			}
			if d, err := ParseDecimal(raw.Raw); err == nil && d.Cmp(Decimal{}) <= 0 {
				p.fail(n.Line, CodeBadValue, "step must be greater than zero")
			}
		},
		goType: reflect.TypeFor[Number](),
		bind:   bindNumber,
		init: func(b *binding, n *Node, s staticState) {
			p := b.ext.(*Number)
			p.Clear()
			if raw, ok := s.textProp(n, "value"); ok {
				if d, ok := readNumber(raw, n, locale{}); ok {
					p.Value, p.Empty = d, false
				}
			}
		},
		input: inputNumber, drawTextInput: textNumber,
		label:   func(r *renderer, n *Node) (labelMode, bool) { return labelFor, r.lit(n, "vertical") == "true" },
		problem: problemNumber,
		said: func(rt *Runtime, n *Node, b *binding) (SnapshotField, bool) {
			p, text := b.ext.(*Number), b.get(n, rt.locale())
			if unit, _ := rt.textProp(n, "unit"); text != "" && unit != "" {
				text += " " + unit
			}
			if p.Empty && p.Value.IsZero() {
				return SnapshotField{"", text}, true
			}
			return SnapshotField{p.Value.String(), text}, true
		},
		cell: &cellCodec{
			typ: reflect.TypeFor[Decimal](), goName: "sform.Decimal", bad: "bad-number",
			show: func(v reflect.Value, n *Node, loc locale) string { return showNumber(v.Interface().(Decimal), n, loc) },
			read: func(raw string, n *Node, loc locale) (reflect.Value, bool) {
				if strings.TrimSpace(raw) == "" {
					return reflect.ValueOf(Decimal{}), true
				}
				d, ok := readNumber(raw, n, loc)
				return reflect.ValueOf(d), ok
			},
		},
	})
}

// places zwraca liczbę miejsc po przecinku: z atrybutu decimals, a bez niego dwa miejsca dla kwoty.
func places(n *Node) (int, bool) {
	v, ok := n.attrs["decimals"]
	if !ok {
		return 2, n.attrs["format"].Raw == "money"
	}
	p, _ := strconv.Atoi(v.Raw)
	return min(p, maxPlaces), true
}

// showNumber zapisuje liczbę tak, jak widzi ją użytkownik: zaokrągloną według pliku i w zapisie, który wynika
// z jej znaczenia.
func showNumber(d Decimal, n *Node, loc locale) string {
	if p, ok := places(n); ok {
		d = d.Round(p, HalfAway)
	}
	return writeNumber(d.String(), n, loc)
}

// writeNumber zapisuje liczbę bez zaokrąglania (granica, warunek filtra). Kwota i ilość mają separator tysięcy,
// a liczba bez znaczenia nie, bo może być rokiem albo numerem. Ilość nie ma zer na końcu: 12,000 kg wygląda jak
// dwanaście tysięcy.
func writeNumber(s string, n *Node, loc locale) string {
	meaning := ""
	if n != nil {
		meaning = n.attrs["format"].Raw
	}
	if meaning == "" {
		return loc.number(s)
	}
	if meaning == "quantity" && strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return loc.grouped(s)
}

func readNumber(raw string, n *Node, loc locale) (Decimal, bool) {
	d, err := loc.decimal(raw)
	if err != nil {
		return Decimal{}, false
	}
	if p, ok := places(n); ok {
		d = d.Round(p, HalfAway)
	}
	return d, true
}

func bindNumber(field any) *binding {
	p := field.(*Number)
	empty := func() bool { return p.Empty && p.Value.IsZero() }
	get := func(n *Node, loc locale) string {
		switch {
		case p.invalid && p.Value.Cmp(p.rawAt) == 0:
			return p.raw
		case empty():
			return ""
		}
		return showNumber(p.Value, n, loc)
	}
	set := func(n *Node, raw string, loc locale) (changed, redraw bool) {
		if raw == get(n, loc) {
			return false, false
		}
		if strings.TrimSpace(raw) == "" {
			changed = !empty()
			p.invalid = false
			p.Clear()
			return changed, raw != ""
		}
		d, ok := readNumber(raw, n, loc)
		if !ok {
			p.raw, p.rawAt, p.invalid = raw, p.Value, true
			return false, false
		}
		p.invalid = false
		changed = empty() || d.Cmp(p.Value) != 0
		p.Value, p.Empty = d, false
		return changed, get(n, loc) != raw
	}
	// Wynik programu dłuższy niż miejsca pola zaokrągla się w polu, nie tylko na ekranie: program czyta potem
	// to, co widzi użytkownik.
	fit := func(n *Node) {
		// Więcej miejsc niż w polu ma tylko wartość od programu (wpis użytkownika jest już zaokrąglony), więc
		// zastępuje ona też tekst, którego nie dało się odczytać.
		if d, ok := places(n); ok && p.Value.Scale() > d {
			p.Value, p.invalid = p.Value.Round(d, HalfAway), false
		}
	}
	return &binding{ctl: &p.Control, ext: p, get: get, set: set, fit: fit}
}

func problemNumber(rt *Runtime, n *Node, value string) string {
	loc := rt.locale()
	d, err := loc.decimal(value)
	if err != nil {
		return loc.msg("bad-number")
	}
	less := func(a, b string) bool {
		x, errX := ParseDecimal(a)
		y, errY := ParseDecimal(b)
		return errX == nil && errY == nil && x.Cmp(y) < 0
	}
	show := func(limit string) string {
		if d, err := ParseDecimal(limit); err == nil {
			limit = d.String()
		}
		return writeNumber(limit, n, loc)
	}
	return rt.limits(n, d.String(), "min", "max", less, show)
}

func inputNumber(r *renderer, ct control) {
	n := ct.n
	if isSlider(n) {
		r.numberSlider(ct)
		return
	}
	unit := r.text(n, "unit")
	ct.unit = unit != "" // czytnik ekranu czyta jednostkę razem z polem
	spinner := r.lit(n, "as") == "spinner"
	step, now, point, group := "", "", "", ""
	if spinner {
		if step = r.lit(n, "step"); step == "" {
			step = "1"
		}
		if d, err := r.st.loc().decimal(ct.value); err == nil {
			now = d.String()
		}
		point, group = r.st.loc().signs()
		r.tag("span", a("class", "sf-spin"))
	}
	r.tag("input", with(r.common(ct), on("readonly", ct.readonly), a("type", "text"),
		a("inputmode", "decimal"), a("class", "sf-input sf-number"), opt("value", ct.value),
		opt("data-min", r.text(n, "min")), opt("data-max", r.text(n, "max")), opt("data-decimals", r.lit(n, "decimals")),
		opt("data-sf-step", step), opt("data-sf-point", point), opt("data-sf-group", group), when(spinner, a("role", "spinbutton")),
		opt("aria-valuenow", now), when(spinner, opt("aria-valuemin", r.text(n, "min"))), when(spinner, opt("aria-valuemax", r.text(n, "max"))))...)
	if spinner {
		// Strzałki są tylko dla myszy i palca; z klawiatury i czytnika ekranu działa samo pole.
		if ct.enabled && !ct.readonly {
			r.b.WriteString(`<span class="sf-spin-up" data-sf-spin="1" aria-hidden="true"></span><span class="sf-spin-down" data-sf-spin="-1" aria-hidden="true"></span>`)
		}
		r.end("span")
	}
	if ct.unit {
		// Jednostka to stały napis za polem; użytkownik jej nie wybiera.
		r.b.WriteString(" ")
		r.tag("span", a("class", "sf-unit"), a("id", ct.id+"-unit"))
		r.esc(unit)
		r.b.WriteString(`</span>`)
	}
	r.b.WriteString("\n")
}

// textNumber: liczba do prawej w polu szerokości z arkusza, jednostka za polem; suwak jako tor z gałką.
func textNumber(t *texter, ct control, w int, c textCtx) block {
	n := ct.n
	if isSlider(n) {
		lo, hi, at := number(t.text(n, "min")), number(t.text(n, "max")), number(ct.value)
		return block{t.slider(ct, t.text(n, "min"), t.text(n, "max"), (at-lo)/(hi-lo), ct.value, w)}
	}
	unit := t.text(n, "unit")
	room := w
	if unit != "" {
		// Jednostka nie może wypchnąć pola poza szerokość: zostawiamy miejsce na najwęższe pole i odstęp.
		least := max(cells(t.g.open)+cells(t.g.shut), cells(t.g.offOpen)+cells(t.g.offShut)) + 1
		unit = t.cut(unit, max(w-least-1, 0))
	}
	if unit != "" {
		room -= cells(unit) + 1
	}
	fw := min(chars(numberRem), max(room, 1))
	if n.attrs["width"].Raw == "narrow" {
		fw = min(chars(narrowRem), fw)
	}
	out := t.box(ct, ct.value, fw, true, "")
	if unit != "" {
		out += " " + unit
	}
	return block{out}
}

// number czyta liczbę do rysunku; zła albo pusta to zero.
func number(s string) float64 {
	d, err := ParseDecimal(s)
	if err != nil {
		return 0
	}
	f, _ := strconv.ParseFloat(d.String(), 64)
	return f
}
