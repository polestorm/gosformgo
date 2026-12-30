package sform

import (
	"reflect"
	"slices"
	"strconv"
	"time"
)

// Summary row and selection of many rows (ADR 0012, stage 4d). Both are opt-in: `summary` on a column
// and `multiselect` on the grid.

// summaryOps are the kinds of a column summary.
var summaryOps = []string{"sum", "count", "min", "max", "avg"}

// summarize computes the column summaries for rows in memory (after the filter, before the split into pages).
func summarize(rt *Runtime, grid *Node, rows reflect.Value, shown []int) map[string]string {
	out := map[string]string{}
	loc := rt.locale()
	for _, col := range gridColumns(grid) {
		op, field := col.attrs["summary"].Raw, col.attrs["field"].Raw
		if op == "" {
			continue
		}
		if op == "count" {
			out[field] = strconv.Itoa(len(shown))
			continue
		}
		var sum, least, most Decimal
		var first, last time.Time
		n, dates := 0, false
		for _, i := range shown {
			f, ok := filled(rows.Index(i).FieldByName(field))
			if !ok {
				continue // an empty cell counts neither towards the sum nor towards the bounds
			}
			switch fieldKind(f.Type()) {
			case kindOfNumber:
				d := asDecimal(f)
				if n == 0 || d.Cmp(least) < 0 {
					least = d
				}
				if n == 0 || d.Cmp(most) > 0 {
					most = d
				}
				sum = sum.Add(d)
				n++
			case kindOfDate:
				t := f.Interface().(time.Time)
				if t.IsZero() {
					continue
				}
				if n == 0 || t.Before(first) {
					first = t
				}
				if n == 0 || t.After(last) {
					last = t
				}
				n, dates = n+1, true
			}
		}
		if n == 0 {
			continue // there is nothing to compute, or the field is neither a number nor a date
		}
		switch {
		case dates && op == "min":
			out[field] = rt.columnText(col, reflect.ValueOf(first))
		case dates && op == "max":
			out[field] = rt.columnText(col, reflect.ValueOf(last))
		case dates:
		case op == "sum":
			out[field] = rt.columnText(col, reflect.ValueOf(sum))
		case op == "min":
			out[field] = rt.columnText(col, reflect.ValueOf(least))
		case op == "max":
			out[field] = rt.columnText(col, reflect.ValueOf(most))
		case op == "avg":
			decimals := 2
			if d, err := strconv.Atoi(col.attrs["decimals"].Raw); err == nil {
				decimals = d
			}
			out[field] = writeNumber(sum.Quo(NewDecimal(int64(n), 0), decimals, HalfAway).String(), col, loc)
		}
	}
	return out
}

// sourceSummary shows the summaries the program gave for a grid with a source: the grid sees only
// one page, so it cannot compute them itself.
func sourceSummary(rt *Runtime, grid *Node, totals map[string]any) map[string]string {
	out := map[string]string{}
	for _, col := range gridColumns(grid) {
		field := col.attrs["field"].Raw
		if v, ok := totals[field]; ok && col.attrs["summary"].Raw != "" && v != nil {
			if can, _ := showable(reflect.TypeOf(v)); can {
				out[field] = rt.columnText(col, reflect.ValueOf(v))
			}
		}
	}
	return out
}

// Checked returns the rows the user ticked in a grid with multiselect, in ascending order.
func (t *Grid[R]) Checked() []int {
	var out []int
	for row := range t.b.checked {
		if row >= 0 && row < len(t.Rows) {
			out = append(out, row)
		}
	}
	slices.Sort(out)
	return out
}

// SetChecked ticks exactly the given rows; with no rows it clears the ticks.
func (t *Grid[R]) SetChecked(rows ...int) {
	t.b.checked = map[int]bool{}
	for _, row := range rows {
		t.b.checked[row] = true
	}
}

func (t *Grid[R]) totals() map[string]any { return t.Totals }

// acceptChecked accepts the selected rows from the page.
func acceptChecked(n *Node, tb gridBinding, values map[string]any, touched map[string]bool) {
	list, ok := values[n.Key+"#checked"].([]any)
	if !ok || n.attrs["multiselect"].Raw != "true" {
		return
	}
	st := tb.state()
	checked := map[int]bool{}
	for _, v := range list {
		if f, ok := v.(float64); ok && int(f) >= 0 && int(f) < tb.rowsValue().Len() {
			checked[int(f)] = true
		}
	}
	if len(checked) != len(st.checked) || !slices.EqualFunc(keysOf(checked), keysOf(st.checked), func(a, b int) bool { return a == b }) {
		st.checked = checked
		touched[n.Key] = true
	}
}

func keysOf(m map[int]bool) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
