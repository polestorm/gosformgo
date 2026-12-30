package sform

import (
	_ "embed"
	"reflect"
	"strings"
)

// Element <chart> (ADR 0065): a chart that only shows data. The file says what to show: the kind of chart and
// the columns of the row, of which the first gives the labels of the horizontal axis, and the next ones the series
// of values. The value has the shape of a grid value (rows with fields), so the data document and DataSchema
// handle it without anything new. Step 1: without a drawing from the program the chart shows the same data as a
// read-only table, on the page and in text.

//go:embed assets/chart.css
var chartCSS string

// Chart is the program side of <chart>. R is the row: a struct with a field for every column of the chart,
// named like the column's field. The first column gives the labels along the axis (a period, a date, a name);
// every other column is one series and its field is a number.
type Chart[R any] struct {
	Rows []R
	Control
}

func (c *Chart[R]) rowsValue() reflect.Value { return reflect.ValueOf(&c.Rows).Elem() }
func (c *Chart[R]) control() *Control        { return &c.Control }

// chartBinding is what the binding must know about Chart[R] without knowing R.
type chartBinding interface {
	rowsValue() reflect.Value
	control() *Control
}

// chartKinds are the kinds of chart; control is a control chart with a centre line and limits.
var chartKinds = []string{"bars", "line", "trend", "control"}

// chartLimits are the attributes of a control chart.
var chartLimits = []string{"center", "lower", "upper"}

var numberRef = attrSpec{kind: kindNumber, ref: true}

func init() {
	register("chart", &element{
		category: "views",
		defaults: map[string]string{"kind": "bars"},
		doc:      "A chart of rows from the program: the first column labels the axis, every other column is a series of numbers. It only shows data.",
		docs: map[string]string{
			"caption":      "The title of the chart.",
			"kind":         "What the chart draws.",
			"kind=bars":    "A bar for every row in each series.",
			"kind=line":    "A line through the rows of each series.",
			"kind=trend":   "Bars with a fitted trend line.",
			"kind=control": "A control chart: the points of one series with the center line and the limits; points outside the limits stand out.",
			"center":       "The center line of a control chart.",
			"lower":        "The lower limit of a control chart.",
			"upper":        "The upper limit of a control chart.",
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{
			"name": required(name), "caption": textRef, "kind": enum(chartKinds...),
			"center": numberRef, "lower": numberRef, "upper": numberRef,
		}),
		asserts: []AssertInfo{
			{Test: `count(column) >= 2`, Code: CodeMissingAttribute, Message: `<chart> needs a <column> with the labels and at least one <column> with a series`},
			{Test: `string(@kind) = 'control' or not(@center or @lower or @upper)`, Code: CodeConflict, Message: `center, lower and upper go only with kind="control"`},
			{Test: `not(string(@kind) = 'control' and count(column) > 2)`, Code: CodeConflict, Message: `a control chart has one series`},
		},
		children: []string{"column"},
		flow:     true, leaf: true, rowScope: true, noCell: true,
		check:     checkChart,
		bindField: bindChart,
		preview:   previewChartField,
		fieldType: func(c Contract, name string) string { return "sform.Chart[" + c.FormName + name + "Row]" },
		render:    renderChart, drawText: textChart,
		css: chartCSS,
	})
}

// checkChart: a chart column only points to a field, so it has field, caption and a number format; the first is
// the labels, the rest are series of numbers.
func checkChart(p *parser, n *Node) {
	for _, col := range n.Children {
		for key := range col.attrs {
			if key != "field" && key != "caption" && key != "format" && key != "decimals" {
				p.fail(col.Line, CodeUnknownAttribute, "a <column> of <chart> has only \"field\", \"caption\", \"format\" and \"decimals\", not %q", key)
			}
		}
	}
	if len(n.Children) < 2 {
		p.fail(n.Line, CodeMissingAttribute, "<chart> needs a <column> with the labels and at least one <column> with a series")
	}
	kind := n.attrs["kind"].Raw
	for _, key := range chartLimits {
		if _, ok := n.attrs[key]; ok && kind != "control" {
			p.fail(n.Line, CodeConflict, "%s goes only with kind=\"control\"", key)
		}
	}
	if kind == "control" && len(n.Children) > 2 {
		p.fail(n.Line, CodeConflict, "a control chart has one series")
	}
	// Series are numbers: the skeleton and the binding require a number as for a column with format.
	for i := range p.contract.Grids {
		if t := &p.contract.Grids[i]; t.Name == n.attrs["name"].Raw {
			for j := 1; j < len(t.Columns); j++ {
				t.Columns[j].Number = true
			}
		}
	}
}

func bindChart(field reflect.Value, name string, c Contract) (*binding, string) {
	var columns []Field
	for _, t := range c.Grids {
		if t.Name == name {
			columns = t.Columns
		}
	}
	var want []string
	for i, col := range columns {
		if i == 0 {
			want = append(want, col.Name+" (text, number or date)")
		} else {
			want = append(want, col.Name+" (number)")
		}
	}
	missing := missingField(name, "Chart[R]", "the fields: "+strings.Join(want, "; "))
	ch, ok := boundField[chartBinding](field)
	if !ok {
		return nil, missing
	}
	row := ch.rowsValue().Type().Elem()
	if row.Kind() != reflect.Struct {
		return nil, missing
	}
	for _, col := range columns {
		f, ok := row.FieldByName(col.Name)
		if !ok || !f.IsExported() {
			return nil, missing
		}
		if can, num := showable(f.Type); !can || col.Number && !num {
			return nil, missing
		}
	}
	return &binding{ctl: ch.control(), ext: ch}, ""
}

// chartRows are the rows of the chart; without a program (a file without a value) there are none.
func chartRows(st state, n *Node) reflect.Value {
	if rt, ok := st.(*Runtime); ok {
		if b := rt.bound[n.Key]; b != nil {
			if ch, ok := b.ext.(chartBinding); ok {
				return ch.rowsValue()
			}
		}
	}
	return reflect.Value{}
}

// chartLimit is a limit of a control chart: a constant from the file or a number from the program in braces.
func chartLimit(st state, n *Node, key string) (Decimal, bool) {
	v, ok := n.attrs[key]
	if !ok {
		return Decimal{}, false
	}
	if v.Ref {
		rt, ok := st.(*Runtime)
		if !ok {
			return Decimal{}, false
		}
		out := rt.call(v.Raw)
		if out, ok := filled(out); ok && out.IsValid() && fieldKind(out.Type()) == kindOfNumber {
			return asDecimal(out), true
		}
		return Decimal{}, false
	}
	d, err := ParseDecimal(v.Raw)
	return d, err == nil
}

// chartTable is the substitute table: column headers and cell texts; out says which value of the control chart
// goes outside the limits.
type chartTable struct {
	head  []string
	cells [][]string
	out   [][]bool
}

func chartData(st state, n *Node) chartTable {
	loc := st.loc()
	var t chartTable
	for _, col := range n.Children {
		caption, ok := col.attrs["caption"]
		if !ok {
			caption = col.attrs["field"]
		}
		t.head = append(t.head, caption.Raw)
	}
	rows := chartRows(st, n)
	if !rows.IsValid() {
		return t
	}
	lower, hasLower := chartLimit(st, n, "lower")
	upper, hasUpper := chartLimit(st, n, "upper")
	for i := range rows.Len() {
		row := rows.Index(i)
		var cells []string
		var out []bool
		for j, col := range n.Children {
			f := row.FieldByName(col.attrs["field"].Raw)
			text, beyond := "", false
			if v, ok := filled(f); ok && v.IsValid() {
				if j > 0 && fieldKind(v.Type()) == kindOfNumber {
					d := asDecimal(v)
					text = showNumber(d, col, loc)
					beyond = hasLower && d.Cmp(lower) < 0 || hasUpper && d.Cmp(upper) > 0
				} else {
					text = showField(v, loc)
				}
			}
			cells = append(cells, text)
			out = append(out, beyond)
		}
		t.cells = append(t.cells, cells)
		t.out = append(t.out, out)
	}
	return t
}

// chartLimitsText is the line with the control chart limits under the table; empty when there are none.
func chartLimitsText(st state, n *Node) string {
	loc := st.loc()
	var parts []string
	for _, key := range []string{"lower", "center", "upper"} {
		if d, ok := chartLimit(st, n, key); ok {
			parts = append(parts, loc.msg("chart-"+key)+": "+showNumber(d, n.Children[1], loc))
		}
	}
	return strings.Join(parts, ", ")
}

func renderChart(r *renderer, n *Node, c ctx) {
	t := chartData(r.st, n)
	r.partOpen(n, c, "sf-chart sf-chart-"+chartKind(n), "chart")
	r.tag("table", a("class", "sf-chart-table"))
	r.tag("thead")
	r.tag("tr")
	for j, h := range t.head {
		r.tag("th", a("scope", "col"), when(j > 0, a("class", "sf-chart-value")))
		r.esc(h)
		r.end("th")
	}
	r.end("tr")
	r.end("thead")
	r.tag("tbody")
	for i, row := range t.cells {
		r.tag("tr")
		for j, text := range row {
			cell := "td"
			if j == 0 {
				cell = "th"
			}
			class := ""
			if j > 0 {
				class = "sf-chart-value"
				if t.out[i][j] {
					class += " sf-chart-out"
				}
			}
			r.tag(cell, when(j == 0, a("scope", "row")), opt("class", class))
			r.esc(text)
			if t.out[i][j] {
				r.b.WriteString(`<span class="sf-hidden-text"> ` + r.message("chart-out") + "</span>")
			}
			r.end(cell)
		}
		r.end("tr")
	}
	r.end("tbody")
	r.end("table")
	if limits := chartLimitsText(r.st, n); limits != "" {
		r.tag("p", a("class", "sf-chart-limits"))
		r.esc(limits)
		r.end("p")
	}
	r.end("div")
}

func chartKind(n *Node) string {
	if k := n.attrs["kind"].Raw; k != "" {
		return k
	}
	return "bars"
}

// textChart: the same table in text; a value outside the limits has an asterisk.
func textChart(t *texter, n *Node, w int, c textCtx) block {
	d := chartData(t.st, n)
	rows := d.cells
	for i := range rows {
		for j := range rows[i] {
			if d.out[i][j] {
				rows[i][j] += "*"
			}
		}
	}
	align := make([]cellAlign, len(d.head))
	for j := 1; j < len(align); j++ {
		align[j] = alignRight
	}
	out := t.tabulate(d.head, rows, align, t.st.loc().msg("no-rows"), w, func(i, j, width int) string { return t.cut(rows[i][j], width) })
	if limits := chartLimitsText(t.st, n); limits != "" {
		out = append(out, wrap(limits, w)...)
	}
	return t.partLabel(n, "caption", w, out)
}

// previewChart: the preview chart has rows of a type composed at run time, like the calendar.
type previewChart struct {
	Chart[struct{}]
	all reflect.Value
}

func (c *previewChart) rowsValue() reflect.Value { return c.all }

func previewChartField(p *previewer, n *Node) any {
	return &previewChart{all: p.rows(p.rowColumns(n), 6)}
}
