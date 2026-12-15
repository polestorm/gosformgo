package sform

import (
	"reflect"
	"strconv"
	"strings"
)

// Number is the program side of <number>. Value is exact (see Decimal). An empty field has Empty set and a
// zero Value; setting a non-zero Value is enough to show it, and Clear empties the field again. To show a
// plain 0, set Value to zero and Empty to false.
type Number struct {
	Value Decimal
	Empty bool
	Control

	// Tekst, którego nie dało się odczytać: zostaje w polu, dopóki program nie zmieni wartości.
	raw      string
	rawAt    Decimal
	invalid  bool
	ownError string
}

// Clear empties the field.
func (n *Number) Clear() { n.Value, n.Empty = Decimal{}, true }

func init() {
	num := attrSpec{kind: kindNumber, ref: true}
	register("number", &element{
		attrs: attrs(valueControl, map[string]attrSpec{"value": num, "min": num, "max": num, "decimals": intLit, "unit": textRef}),
		flow:  true, control: true, leaf: true,
		goType: reflect.TypeFor[Number](),
		bind:   bindNumber,
		init: func(b *binding, n *Node, s staticState) {
			p := b.ext.(*Number)
			p.Clear()
			if raw, ok := s.textProp(n, "value"); ok {
				if d, ok := readNumber(raw, n); ok {
					p.Value, p.Empty = d, false
				}
			}
		},
		input: inputNumber,
		cell: &cellCodec{
			typ: reflect.TypeFor[Decimal](), goName: "sform.Decimal", bad: "bad-number",
			show: func(v reflect.Value, n *Node, loc locale) string { return showNumber(v.Interface().(Decimal), n, loc) },
			read: func(raw string, n *Node) (reflect.Value, bool) {
				if strings.TrimSpace(raw) == "" {
					return reflect.ValueOf(Decimal{}), true
				}
				d, ok := readNumber(raw, n)
				return reflect.ValueOf(d), ok
			},
		},
	})
}

// places zwraca liczbę miejsc po przecinku z atrybutu decimals.
func places(n *Node) (int, bool) {
	v, ok := n.attrs["decimals"]
	if !ok {
		return 0, false
	}
	p, _ := strconv.Atoi(v.Raw)
	return min(p, maxScale), true
}

// showNumber zapisuje liczbę tak, jak widzi ją użytkownik: z liczbą miejsc z atrybutu decimals i ze znakiem
// dziesiętnym języka okna.
func showNumber(d Decimal, n *Node, loc locale) string {
	if p, ok := places(n); ok {
		d = d.Round(p)
	}
	return loc.number(d.String())
}

func readNumber(raw string, n *Node) (Decimal, bool) {
	d, err := ParseDecimal(raw)
	if err != nil {
		return Decimal{}, false
	}
	if p, ok := places(n); ok {
		d = d.Round(p)
	}
	return d, true
}

func bindNumber(field any) *binding {
	p := field.(*Number)
	empty := func() bool { return p.Empty && p.Value.IsZero() }
	get := func(n *Node, loc locale) string {
		switch {
		case p.invalid && p.Value == p.rawAt:
			return p.raw
		case empty():
			return ""
		}
		return showNumber(p.Value, n, loc)
	}
	// Komunikat biblioteki znika, gdy tylko wartość da się odczytać; komunikatu programu nie ruszamy.
	clearError := func() {
		if p.ownError != "" && p.Error == p.ownError {
			p.Error = ""
		}
		p.invalid, p.ownError = false, ""
	}
	set := func(n *Node, raw string, loc locale) (changed, redraw bool) {
		if raw == get(n, loc) {
			return false, false
		}
		if strings.TrimSpace(raw) == "" {
			changed = !empty()
			clearError()
			p.Clear()
			return changed, raw != ""
		}
		d, ok := readNumber(raw, n)
		if !ok {
			clearError()
			p.raw, p.rawAt, p.invalid = raw, p.Value, true
			p.ownError = loc.msg("bad-number")
			p.Error = p.ownError
			return false, false
		}
		clearError()
		changed = empty() || d.Cmp(p.Value) != 0
		p.Value, p.Empty = d, false
		return changed, get(n, loc) != raw
	}
	return &binding{ctl: &p.Control, ext: p, get: get, set: set}
}

func inputNumber(r *renderer, ct control) {
	n := ct.n
	r.tag("input", with(r.common(ct), on("readonly", ct.readonly), a("type", "text"),
		a("inputmode", "decimal"), a("class", "sf-input sf-number"), opt("value", ct.value),
		opt("data-min", r.text(n, "min")), opt("data-max", r.text(n, "max")), opt("data-decimals", r.lit(n, "decimals")))...)
	if unit := r.text(n, "unit"); unit != "" {
		// Jednostka to stały napis za polem; użytkownik jej nie wybiera.
		r.b.WriteString(` <span class="sf-unit">`)
		r.esc(unit)
		r.b.WriteString(`</span>`)
	}
	r.b.WriteString("\n")
}
