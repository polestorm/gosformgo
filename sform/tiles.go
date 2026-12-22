package sform

import (
	_ "embed"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Element <tiles>: wskaźniki na pulpicie (ADR 0056, „Dalej”): kafelki z nazwą, wartością, jednostką, kierunkiem
// zmiany i krótkim objaśnieniem, z tonem. Wartości liczy program (liczba otwartych niezgodności, CAPA po
// terminie); kliknięcie kafelka woła onopen z jego numerem w Tiles.Chosen, np. żeby otworzyć listę.

//go:embed assets/tiles.css
var tilesCSS string

// Tiles is the program side of <tiles>: indicators shown side by side. Chosen is the index of the tile the user
// opened, set before onopen is called.
type Tiles struct {
	Items  []Tile
	Chosen int
	Control
}

// Tile is one indicator. Value is already written as the user should see it.
type Tile struct {
	Caption string // what is counted, such as "Open nonconformities"
	Value   string // such as "12" or "94.5"
	Unit    string // such as "%"
	Trend   string // "up", "down" or empty: the direction since the previous period
	Note    string // a short explanation, such as "3 more than last month"
	Tone    string // neutral, info, success, warning or danger
}

func init() {
	register("tiles", &element{
		doc: "Indicators of a dashboard: tiles with a name, a value, its unit, the direction of change and a short note. The program computes the values.",
		docs: map[string]string{
			"onopen": "The procedure called when the user opens a tile, such as to show its list.",
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{"name": required(name), "caption": textRef, "onopen": event}),
		flow:  true, leaf: true, css: tilesCSS,
		goType: reflect.TypeFor[Tiles](),
		bind:   func(field any) *binding { p := field.(*Tiles); return &binding{ctl: &p.Control, ext: p} },
		preview: func(*previewer, *Node) any {
			return &Tiles{Items: []Tile{
				{Caption: "Open nonconformities", Value: "12", Trend: "up", Note: "3 more than in November", Tone: "warning"},
				{Caption: "CAPA overdue", Value: "2", Note: "CAPA-2026-004, CAPA-2026-009", Tone: "danger"},
				{Caption: "Training done", Value: "94.5", Unit: "%", Trend: "up", Tone: "success"},
				{Caption: "Complaints this year", Value: "7", Trend: "down"},
			}}
		},
		event: func(rt *Runtime, n *Node, b *binding, arg string) {
			t := b.ext.(*Tiles)
			if verb, i := actArg(arg, len(t.Items)); verb == "open" && i >= 0 {
				t.Chosen = i
				callOn(rt, n, "onopen")
			}
		},
		render: renderTiles, drawText: textTiles,
	})
}

func tilesOf(st state, n *Node) []Tile {
	if rt, ok := st.(*Runtime); ok {
		return rt.bound[n.Key].ext.(*Tiles).Items
	}
	return nil
}

// trendGlyph to strzałka kierunku zmiany w zestawie znaków odbiorcy.
func trendGlyph(trend string, g *glyphs) string {
	switch trend {
	case "up":
		return g.up
	case "down":
		return g.down
	}
	return ""
}

func renderTiles(r *renderer, n *Node, c ctx) {
	items := tilesOf(r.st, n)
	_, opens := n.attrs["onopen"]
	enabled := r.partOpen(n, c, "sf-tiles", "tiles")
	r.tag("ul")
	for i, t := range items {
		class := "sf-tile"
		if slices.Contains(tones, t.Tone) {
			class += " sf-tone-" + t.Tone
		}
		r.tag("li")
		if opens {
			r.tag("button", a("type", "button"), a("class", class), a("data-sf-act", n.Key), a("data-sf-arg", "open:"+strconv.Itoa(i)), on("disabled", !enabled))
		} else {
			r.tag("div", a("class", class))
		}
		part := func(class, text string) {
			if text != "" {
				r.b.WriteString(`<span class="` + class + `">`)
				r.esc(text)
				r.b.WriteString("</span>")
			}
		}
		part("sf-tile-caption", t.Caption)
		r.b.WriteString(`<span class="sf-tile-value">`)
		r.esc(t.Value)
		part("sf-tile-unit", t.Unit)
		if g := trendGlyph(t.Trend, &unicodeGlyphs); g != "" {
			r.b.WriteString(`<span class="sf-tile-trend" title="` + r.message("trend-"+t.Trend) + `">`)
			r.esc(g)
			r.b.WriteString(`<span class="sf-hidden-text">` + r.message("trend-"+t.Trend) + "</span></span>")
		}
		r.b.WriteString("</span>")
		part("sf-tile-note", t.Note)
		if opens {
			r.end("button")
		} else {
			r.end("div")
		}
		r.end("li")
	}
	r.end("ul")
	r.end("div")
}

// textTiles: kafelek w wierszu: nazwa, wartość z jednostką i strzałką, objaśnienie w nawiasie.
func textTiles(t *texter, n *Node, w int, c textCtx) block {
	var out block
	for _, x := range tilesOf(t.st, n) {
		line := x.Caption + ": " + strings.TrimSpace(x.Value+" "+x.Unit)
		if g := trendGlyph(x.Trend, t.g); g != "" {
			line += " " + g
		}
		if x.Note != "" {
			line += " (" + x.Note + ")"
		}
		for i, s := range wrap(line, w-2) {
			lead := "- "
			if i > 0 {
				lead = "  "
			}
			out = append(out, lead+t.cut(s, w-2))
		}
	}
	return t.partLabel(n, "caption", w, out)
}
