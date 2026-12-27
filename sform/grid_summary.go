package sform

import (
	"reflect"
	"slices"
	"strconv"
	"time"
)

// Wiersz podsumowania i zaznaczanie wielu wierszy (ADR 0012, etap 4d). Oba są opt-in: `summary` na kolumnie
// i `multiselect` na tabeli.

// summaryOps to rodzaje podsumowania kolumny.
var summaryOps = []string{"sum", "count", "min", "max", "avg"}

// summarize liczy podsumowania kolumn dla wierszy w pamięci (po filtrze, przed podziałem na strony).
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
				continue // pusta komórka nie liczy się do sumy ani do granic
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
			continue // nie ma czego liczyć albo pole nie jest liczbą ani datą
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

// sourceSummary pokazuje podsumowania, które program podał dla tabeli ze źródłem: tabela widzi tylko
// jedną stronę, więc sama ich nie policzy.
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

// acceptChecked przyjmuje ze strony zaznaczone wiersze.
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
