package sform

import (
	_ "embed"
	"strconv"
	"strings"
)

// The slider (ADR 0028) is a form of two controls: a number on a scale and a choice of a few named states. It is
// drawn by the browser's ordinary slider, and the page keeps the value in the program's notation separately
// (data-sf-text), because the slider knows only numbers and always shows some, also when nobody has chosen
// anything.

//go:embed assets/slider.css
var sliderCSS string

//go:embed assets/slider.js
var sliderJS string

const (
	maxTicks = 50 // more ticks merge into a bar
	maxTexts = 11 // with more ticks only the ends have labels
	maxStops = 12
)

// sliderAttrs are the attributes of the as="slider" form.
var sliderAttrs = map[string]attrSpec{"vertical": boolLit}

func isSlider(n *Node) bool { return n.attrs["as"].Raw == "slider" }

func checkSlider(p *parser, n *Node) {
	if isSlider(n) {
		return
	}
	for _, key := range []string{"vertical", "ticks"} {
		if _, ok := n.attrs[key]; ok {
			p.fail(n.Line, CodeConflict, `%s needs as="slider"`, key)
		}
	}
}

// checkNumberSlider: the scale must have both ends, and the tick scale a sensible number of ticks.
func checkNumberSlider(p *parser, n *Node) {
	checkSlider(p, n)
	if !isSlider(n) {
		return
	}
	low, hasLow := n.attrs["min"]
	high, hasHigh := n.attrs["max"]
	if !hasLow || !hasHigh {
		p.fail(n.Line, CodeMissingAttribute, `as="slider" needs "min" and "max"`)
		return
	}
	from, errLow := ParseDecimal(low.Raw)
	to, errHigh := ParseDecimal(high.Raw)
	known := !low.Ref && !high.Ref && errLow == nil && errHigh == nil
	if known && to.Cmp(from) <= 0 {
		p.fail(n.Line, CodeBadValue, "max must be greater than min")
		return
	}
	if raw, ok := n.attrs["ticks"]; ok {
		every, err := ParseDecimal(raw.Raw)
		switch {
		case err != nil: // the core reports a wrong notation of a number
		case every.Sign() <= 0:
			p.fail(n.Line, CodeBadValue, "ticks must be greater than zero")
		case known && len(tickMarks(from, to, every)) == 0:
			p.fail(n.Line, CodeBadValue, "ticks: more than %d marks between min and max", maxTicks)
		}
	}
}

func checkChoiceSlider(p *parser, n *Node) {
	checkSlider(p, n)
	if !isSlider(n) || len(n.Children) == 0 {
		return
	}
	if k := len(n.Children); k < 2 || k > maxStops {
		p.fail(n.Line, CodeConflict, `as="slider" needs 2 to %d items`, maxStops)
	}
	for _, it := range n.Children {
		if it.attrs["enabled"].Raw == "false" {
			p.fail(it.Line, CodeConflict, `as="slider" cannot have a disabled item`)
		}
	}
}

// tickMarks returns the positions of ticks from min every every; nothing when there would be too many.
func tickMarks(from, to, every Decimal) []Decimal {
	var out []Decimal
	for at := from; at.Cmp(to) <= 0; at = at.Add(every) {
		if len(out) == maxTicks {
			return nil
		}
		out = append(out, at)
	}
	return out
}

// slider is everything that makes a number slider differ from a choice slider.
type slider struct {
	min, max, step, at string // for the browser: with a dot
	shown              string // the value in words; empty means „nic nie wybrano” ("nothing chosen")
	point, unit        string
	stops              []Item
	ticks              []Decimal
	tickText           func(Decimal) string
	from, to           Decimal
	off                bool // the scale cannot be drawn (the program gave wrong bounds)
}

func (r *renderer) slider(ct control, s slider) {
	n := ct.n
	class := "sf-slider"
	if r.lit(n, "vertical") == "true" {
		class += " sf-slider-up"
	}
	if len(s.stops) > 0 {
		class += " sf-slider-named sf-slider-n" + strconv.Itoa(len(s.stops))
	}
	none := r.message("not-chosen")
	empty := ct.value == ""
	said := s.shown
	if empty {
		said = none
	}
	r.tag("div", a("class", class), on("data-empty", empty))
	r.tag("div", a("class", "sf-slider-line"))
	r.tag("input", with(r.common(ct), a("type", "range"), a("class", "sf-range"), a("data-sf-text", ct.value),
		a("min", s.min), a("max", s.max), a("step", s.step), a("value", s.at), a("aria-valuetext", said),
		a("data-none", none), opt("data-sf-point", s.point), opt("data-unit", s.unit),
		on("disabled", ct.enabled && (ct.readonly || s.off)))...)
	switch {
	case len(s.stops) > 0:
		// The labels are part of the slider: a screen reader reads the state's name from the slider itself.
		r.tag("div", a("class", "sf-slider-stops"), a("aria-hidden", "true"))
		for _, it := range s.stops {
			class := "sf-slider-stop"
			if it.Value == ct.value && !empty {
				class += " sf-slider-on"
			}
			r.tag("span", a("class", class), a("data-sf-stop", it.Value), opt("title", it.Hint))
			r.esc(it.Caption)
			r.end("span")
		}
		r.end("div")
	case len(s.ticks) > 0:
		r.ticks(s, r.lit(n, "vertical") == "true")
	}
	r.end("div")
	r.tag("output", a("class", "sf-slider-value"), a("for", ct.id), a("aria-hidden", "true"))
	if empty || len(s.stops) == 0 || !hasItem(s.stops, ct.value) {
		r.esc(said)
	}
	r.end("output")
	if ct.enabled && !ct.readonly && r.lit(n, "required") != "true" {
		r.tag("button", a("type", "button"), a("class", "sf-slider-clear"), a("aria-label", r.message("clear")), a("title", r.message("clear")))
		r.esc("×")
		r.end("button")
	}
	r.end("div")
}

// ticks draws the tick scale as SVG: the page does not allow style in an attribute, and the tick positions depend
// on numbers.
func (r *renderer) ticks(s slider, vertical bool) {
	r.tag("svg", a("class", "sf-slider-ticks"), a("aria-hidden", "true"))
	span := s.to.Sub(s.from)
	for i, t := range s.ticks {
		part := t.Sub(s.from).Float64() / span.Float64() * 100
		if vertical {
			part = 100 - part
		}
		at := strconv.FormatFloat(part, 'f', 2, 64) + "%"
		text := ""
		if len(s.ticks) <= maxTexts || i == 0 || i == len(s.ticks)-1 {
			text = s.tickText(t)
		}
		if vertical {
			r.tag("line", a("x1", "0"), a("x2", "6"), a("y1", at), a("y2", at))
			r.end("line")
			if text != "" {
				r.tag("text", a("x", "11"), a("y", at), a("dy", "0.35em"))
			}
		} else {
			r.tag("line", a("x1", at), a("x2", at), a("y1", "0"), a("y2", "6"))
			r.end("line")
			if text != "" {
				r.tag("text", a("x", at), a("y", "1.5em"), a("text-anchor", "middle"))
			}
		}
		if text != "" {
			r.esc(text)
			r.end("text")
		}
	}
	r.end("svg")
}

func (r *renderer) numberSlider(ct control) {
	n, loc := ct.n, r.st.loc()
	s := slider{min: "0", max: "1", step: "1", unit: r.text(n, "unit")}
	s.point, _ = loc.signs()
	if raw := r.lit(n, "step"); raw != "" {
		if d, err := ParseDecimal(raw); err == nil {
			s.step = d.String()
		}
	}
	from, errLow := ParseDecimal(r.text(n, "min"))
	to, errHigh := ParseDecimal(r.text(n, "max"))
	if errLow != nil || errHigh != nil || to.Cmp(from) <= 0 {
		s.off = true
	} else {
		s.from, s.to, s.min, s.max = from, to, from.String(), to.String()
		if every, err := ParseDecimal(r.lit(n, "ticks")); err == nil && every.Sign() > 0 {
			s.ticks = tickMarks(from, to, every)
			s.tickText = func(d Decimal) string { return writeNumber(d.String(), n, loc) }
		}
	}
	s.at, s.shown = s.min, strings.TrimSpace(ct.value+" "+s.unit)
	if d, err := loc.decimal(ct.value); err == nil {
		s.at = d.String()
	}
	r.slider(ct, s)
}

// choiceSlider returns false when the items from the program cannot be placed on a scale; the control is then an
// ordinary list.
func (r *renderer) choiceSlider(ct control, items []Item) bool {
	if len(items) < 2 || len(items) > maxStops {
		return false
	}
	s := slider{min: "0", max: strconv.Itoa(len(items) - 1), step: "1", at: "0", shown: ct.value, stops: items}
	for i, it := range items {
		if it.Disabled {
			return false
		}
		if it.Value == ct.value && ct.value != "" {
			s.at, s.shown = strconv.Itoa(i), it.Caption
		}
	}
	r.slider(ct, s)
	return true
}

// slider draws the slider's track with the knob at position at (0–1), the ends from and to, and the shown value.
func (t *texter) slider(ct control, from, to string, at float64, shown string, w int) string {
	track := t.g.track
	if !ct.enabled {
		track = t.g.offTrack
	}
	room := w - cells(from) - cells(to) - cells(shown) - cells(t.g.trackL) - cells(t.g.trackR) - 4
	size := min(max(room, 5), 24)
	pos := 0
	if at > 0 && at <= 1 {
		pos = int(at*float64(size-1) + 0.5)
	}
	line := strings.Repeat(track, pos) + t.g.knob + strings.Repeat(track, size-1-pos)
	return t.cut(from+" "+t.g.trackL+line+t.g.trackR+" "+to+"  "+shown, w)
}
