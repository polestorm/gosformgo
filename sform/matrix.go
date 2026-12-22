package sform

import (
	_ "embed"
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// Element <matrix>: ocena z dwóch skal naraz, np. ryzyko z prawdopodobieństwa i skutku (ADR 0031).

//go:embed assets/matrix.css
var matrixCSS string

//go:embed assets/matrix.js
var matrixJS string

const maxCells = 12 // szersza siatka nie mieści się na ekranie

// Matrix is the program side of <matrix>: Row and Column hold the values of the two steps, one of <rows> and
// one of <columns>, that the user has chosen together. Both are empty as long as nothing is chosen.
type Matrix struct {
	Row, Column string
	Control

	level func(row, col string) string
}

// Level returns the value of the <level> that the form file gives to the chosen cell, or "" when nothing is
// chosen or the matrix has no levels.
func (m *Matrix) Level() string {
	if m.level == nil {
		return ""
	}
	return m.level(m.Row, m.Column)
}

func init() {
	register("matrix", &element{
		doc:      "A rating on two scales at once, such as a risk from its likelihood and its impact.",
		attrs:    valueControl,
		children: []string{"level", "columns", "rows"},
		flow:     true, control: true, leaf: true, noCell: true,
		check:  checkMatrix,
		goType: reflect.TypeFor[Matrix](),
		bind:   func(field any) *binding { p := field.(*Matrix); return &binding{ctl: &p.Control, ext: p} },
		attach: func(_ *Runtime, n *Node, b *binding) {
			b.ext.(*Matrix).level = func(row, col string) string {
				if c, ok := readMatrix(n).cell(row, col); ok {
					return c.level.value
				}
				return ""
			}
		},
		empty:  func(b *binding) bool { p := b.ext.(*Matrix); return p.Row == "" && p.Column == "" },
		accept: acceptMatrix,
		said: func(_ *Runtime, n *Node, b *binding) (SnapshotField, bool) {
			p := b.ext.(*Matrix)
			c, ok := readMatrix(n).cell(p.Row, p.Column)
			if !ok {
				return SnapshotField{}, true
			}
			return SnapshotField{c.sent(), c.text()}, true
		},
		input: inputMatrix, drawTextInput: textMatrix,
		label: func(*renderer, *Node) (labelMode, bool) { return labelGroup, true },
		css:   matrixCSS, js: matrixJS,
	})
	scale := func(doc string) *element {
		return &element{attrs: map[string]attrSpec{"caption": textLit}, children: []string{"step"}, doc: doc,
			docs: map[string]string{"caption": "The name of the scale."}}
	}
	register("columns", scale("The scale across the matrix, such as the impact; its steps are the columns."))
	register("rows", scale("The scale down the matrix, such as the likelihood; its steps are the rows."))
	register("step", &element{attrs: map[string]attrSpec{"value": required(textLit), "caption": textLit, "hint": textLit, "levels": textLit},
		doc: "One step of a scale of the matrix.",
		docs: map[string]string{
			"value":   "The value of the step.",
			"caption": "The text of the step; the value when not given.",
			"levels":  "In a step of the rows, the levels of its cells from the first column on, as level values separated by spaces.",
		},
	})
	register("level", &element{attrs: map[string]attrSpec{"value": required(textLit), "caption": textLit, "tone": enum(tones...)},
		doc: "A level a cell of the matrix can have, such as low, medium or high risk.",
		docs: map[string]string{
			"value":   "The value of the level.",
			"caption": "The text of the level; the value when not given.",
			"tone":    "The meaning of the level; the theme gives the colour.",
		},
	})
}

type gridLevel struct{ value, label, tone string }

// matrixCells to macierz z pliku, w jego kolejności.
type matrixCells struct {
	rowLabel, colLabel string
	rows, cols         []Item
	levels             [][]gridLevel // poziom każdego pola; puste, gdy macierz ich nie ma
}

// matrixCell to jedno pole: pozycje na obu skalach i poziom.
type matrixCell struct {
	g        *matrixCells
	row, col Item
	level    gridLevel
}

// scaleOf zwraca stopnie jednej skali i jej nazwę.
func scaleOf(n *Node, kind string) (steps []*Node, label string) {
	for _, c := range childrenOf(n, kind) {
		return c.Children, c.attrs["caption"].Raw
	}
	return nil, ""
}

func readMatrix(n *Node) *matrixCells {
	named := func(c *Node) string {
		if label := c.attrs["caption"].Raw; label != "" {
			return label
		}
		return c.attrs["value"].Raw
	}
	item := func(c *Node) Item {
		return Item{Value: c.attrs["value"].Raw, Caption: named(c), Hint: c.attrs["hint"].Raw}
	}
	byValue := map[string]gridLevel{}
	for _, c := range childrenOf(n, "level") {
		v := c.attrs["value"].Raw
		byValue[v] = gridLevel{v, named(c), c.attrs["tone"].Raw}
	}
	g := &matrixCells{}
	var rows, cols []*Node
	rows, g.rowLabel = scaleOf(n, "rows")
	cols, g.colLabel = scaleOf(n, "columns")
	for _, c := range cols {
		g.cols = append(g.cols, item(c))
	}
	for _, c := range rows {
		g.rows = append(g.rows, item(c))
		line := make([]gridLevel, len(g.cols))
		for i, v := range strings.Fields(c.attrs["levels"].Raw) {
			if i < len(line) {
				line[i] = byValue[v]
			}
		}
		g.levels = append(g.levels, line)
	}
	return g
}

func (g *matrixCells) at(i, j int) matrixCell {
	return matrixCell{g, g.rows[i], g.cols[j], g.levels[i][j]}
}

// cell znajduje pole po wartościach z obu skal; false, gdy którejś nie ma w pliku.
func (g *matrixCells) cell(row, col string) (matrixCell, bool) {
	i := slices.IndexFunc(g.rows, func(it Item) bool { return it.Value == row })
	j := slices.IndexFunc(g.cols, func(it Item) bool { return it.Value == col })
	if i < 0 || j < 0 {
		return matrixCell{}, false
	}
	return g.at(i, j), true
}

// text to wybór słowami: pod siatką, w czytniku ekranu i w historii zmian. Nazwy skal są potrzebne, bo samo
// „Tak, Nie” nic nie mówi.
func (c matrixCell) text() string {
	step := func(scale string, it Item) string {
		if scale == "" {
			return it.Caption
		}
		return scale + ": " + it.Caption
	}
	text := step(c.g.rowLabel, c.row) + ", " + step(c.g.colLabel, c.col)
	if c.level.label != "" {
		return c.level.label + " (" + text + ")"
	}
	return text
}

// sent to zapis pola, którym posługuje się strona.
func (c matrixCell) sent() string {
	text, _ := json.Marshal([2]string{c.row.Value, c.col.Value})
	return string(text)
}

func checkMatrix(p *parser, n *Node) {
	values := func(kind string, nodes []*Node) map[string]bool {
		seen := map[string]bool{}
		for _, c := range nodes {
			v := c.attrs["value"].Raw
			switch {
			case v == "" || kind == "level" && len(strings.Fields(v)) != 1:
				p.fail(c.Line, CodeBadValue, "<%s> needs a value that is not empty; the value of a <level> is one word", kind)
			case seen[v]:
				p.fail(c.Line, CodeConflict, "<%s> value %q is repeated", kind, v)
			}
			seen[v] = true
		}
		return seen
	}
	levels := values("level", childrenOf(n, "level"))
	for _, kind := range []string{"rows", "columns"} {
		steps, _ := scaleOf(n, kind)
		values("step", steps)
		if len(childrenOf(n, kind)) != 1 || len(steps) < 2 || len(steps) > maxCells {
			p.fail(n.Line, CodeConflict, "<matrix> needs one <%s> with 2 to %d <step> elements", kind, maxCells)
		}
	}
	cols, _ := scaleOf(n, "columns")
	for _, c := range cols {
		if _, ok := c.attrs["levels"]; ok {
			p.fail(c.Line, CodeConflict, "levels belongs to a <step> of <rows>")
		}
	}
	rows, _ := scaleOf(n, "rows")
	for _, c := range rows {
		given := strings.Fields(c.attrs["levels"].Raw)
		if len(levels) > 0 && len(given) != len(cols) {
			p.fail(c.Line, CodeConflict, "levels: %d given, the matrix has %d columns", len(given), len(cols))
		}
		for _, v := range given {
			if !levels[v] {
				p.fail(c.Line, CodeBadValue, "levels: %q is not the value of any <level>", v)
			}
		}
	}
}

// acceptMatrix przyjmuje ze strony pole siatki albo pusty tekst, który cofa wybór.
func acceptMatrix(_ *Runtime, n *Node, b *binding, values map[string]any, seen *snapshot, touched map[string]bool) []change {
	raw, ok := values[n.Key].(string)
	if !ok || !seen.editable[n.Key] {
		return nil
	}
	p := b.ext.(*Matrix)
	var sent [2]string
	if raw != "" {
		if json.Unmarshal([]byte(raw), &sent) != nil {
			return nil
		}
		if _, ok := readMatrix(n).cell(sent[0], sent[1]); !ok {
			return nil
		}
	}
	if sent == [2]string{p.Row, p.Column} {
		return nil
	}
	p.Row, p.Column = sent[0], sent[1]
	touched[n.Key] = true
	return []change{{n: n, row: -1}}
}

func inputMatrix(r *renderer, ct control) {
	n := ct.n
	g := readMatrix(n)
	var chosen matrixCell
	var picked bool
	if rt, ok := r.st.(*Runtime); ok {
		p := rt.bound[n.Key].ext.(*Matrix)
		chosen, picked = g.cell(p.Row, p.Column)
	}
	usable := ct.enabled && !ct.readonly
	none := r.message("not-chosen")
	value, said := "", none
	if picked {
		value, said = chosen.sent(), chosen.text()
	}
	r.tag("div", a("class", "sf-matrix"), a("id", ct.id), a("role", "radiogroup"), when(ct.aria == "", a("aria-labelledby", ct.id+"-label")),
		opt("aria-label", ct.aria), opt("aria-describedby", ct.describedBy()), a("data-sf-text", value), a("data-none", none))
	r.b.WriteString("\n")
	// Tabela służy układowi: pełną nazwę pola, z obiema skalami, niesie samo pole.
	r.tag("div", a("class", "sf-matrix-scroll"))
	r.tag("table", a("role", "presentation"))
	r.tag("thead")
	r.tag("tr")
	r.tag("td", a("class", "sf-matrix-axis"), when(g.colLabel != "", a("rowspan", "2")))
	r.esc(g.rowLabel)
	r.end("td")
	if g.colLabel != "" {
		r.tag("td", a("class", "sf-matrix-axis"), a("colspan", strconv.Itoa(len(g.cols))))
		r.esc(g.colLabel)
		r.end("td")
		r.end("tr")
		r.tag("tr")
	}
	head := func(it Item) {
		r.tag("th")
		r.esc(it.Caption)
		if it.Hint != "" {
			r.tag("span", a("class", "sf-item-hint"))
			r.esc(it.Hint)
			r.end("span")
		}
		r.end("th")
	}
	for _, it := range g.cols {
		head(it)
	}
	r.end("tr")
	r.end("thead")
	r.tag("tbody")
	for i, it := range g.rows {
		r.tag("tr")
		head(it)
		for j := range g.cols {
			c := g.at(i, j)
			class := "sf-matrix-cell"
			if c.level.tone != "" {
				class += " sf-tone-" + c.level.tone
			}
			if c.level.label == "" {
				class += " sf-matrix-bare"
			}
			r.tag("td")
			r.tag("label", a("class", class))
			r.tag("input", a("type", "radio"), a("id", ct.id+"-"+strconv.Itoa(i)+"-"+strconv.Itoa(j)), a("name", ct.key), when(ct.named, a("data-sf-value", ct.key)),
				a("value", c.sent()), a("aria-label", c.text()), on("checked", c.sent() == value), on("disabled", !usable),
				when(ct.err != "", a("aria-invalid", "true")), opt("data-update", r.lit(n, "update")))
			r.esc(c.level.label)
			r.end("label")
			r.end("td")
		}
		r.end("tr")
	}
	r.end("tbody")
	r.end("table")
	r.end("div")
	r.tag("div", a("class", "sf-matrix-said"))
	r.tag("output", a("for", ct.id), a("aria-hidden", "true"))
	r.esc(said)
	r.end("output")
	if usable {
		r.tag("button", a("type", "button"), a("class", "sf-matrix-clear"), a("aria-label", r.message("clear")), a("title", r.message("clear")))
		r.esc("×")
		r.end("button")
	}
	r.end("div")
	r.end("div")
}

// textMatrix: siatka z nagłówkami obu skal; wybrane pole ma zaznaczony znacznik, pod siatką słowny opis wyboru.
func textMatrix(t *texter, ct control, w int, c textCtx) block {
	g := readMatrix(ct.n)
	var chosen matrixCell
	var picked bool
	if rt, ok := t.st.(*Runtime); ok {
		p := rt.bound[ct.n.Key].ext.(*Matrix)
		chosen, picked = g.cell(p.Row, p.Column)
	}
	usable := ct.enabled && !ct.readonly
	head := []string{g.rowLabel}
	for _, it := range g.cols {
		head = append(head, it.Caption)
	}
	rows := make([][]string, len(g.rows))
	for i, it := range g.rows {
		rows[i] = []string{it.Caption}
		for j := range g.cols {
			cell := g.at(i, j)
			mark := t.mark(true, picked && cell.sent() == chosen.sent(), usable)
			rows[i] = append(rows[i], strings.TrimSpace(mark+" "+cell.level.label))
		}
	}
	out := t.tabulate(head, rows, nil, "", w, func(i, j, width int) string { return t.cut(rows[i][j], width) })
	if g.colLabel != "" && len(out) > 0 {
		// Skala kolumn stoi nad kolumnami: od pierwszego rozgałęzienia górnej krawędzi.
		top := strings.TrimPrefix(out[0], t.g.tl)
		at := cells(t.g.tl) + cells(top[:strings.Index(top, t.g.teeDown)]) + 2
		out = append(block{t.cut(spaces(at)+g.colLabel, w)}, out...)
	}
	said := t.msg("not-chosen")
	if picked {
		said = chosen.text()
	}
	return append(out, wrap(said, w)...)
}
