package sform

import (
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Filtr tabeli przeglądowej (ADR 0012, etap 4b): jeden warunek na kolumnę, rodzaje warunków według typu pola.
// Warunek wpisuje użytkownik albo ustawia program; pliku formularza dotyczy tylko „filterable”.

// FilterOp is the kind of a condition on one column.
type FilterOp string

// The conditions a grid can put on a column. Text fields take the first six and the two about emptiness,
// numbers and dates the comparisons and FilterBetween, dates also the two about emptiness, bool fields
// only FilterEquals.
const (
	FilterContains    FilterOp = "contains"
	FilterNotContains FilterOp = "notcontains"
	FilterEquals      FilterOp = "eq"
	FilterNotEquals   FilterOp = "ne"
	FilterStartsWith  FilterOp = "starts"
	FilterEndsWith    FilterOp = "ends"
	FilterLess        FilterOp = "lt"
	FilterLessEq      FilterOp = "le"
	FilterGreater     FilterOp = "gt"
	FilterGreaterEq   FilterOp = "ge"
	FilterBetween     FilterOp = "between" // Value and To, both inclusive; either may be nil
	FilterEmpty       FilterOp = "empty"
	FilterNotEmpty    FilterOp = "notempty"
)

// Filter is one condition of a grid: a field of the row, the kind of condition and its value. Value (and
// To, for FilterBetween) is a string for a text field, a Decimal for any number, a time.Time for a date and
// a bool for a bool field; it is nil where the condition needs none.
type Filter struct {
	Field string
	Op    FilterOp
	Value any
	To    any
}

// Rodzaje pól z punktu widzenia filtra.
const (
	kindOfText   = "text"
	kindOfNumber = "number"
	kindOfDate   = "date"
	kindOfBool   = "bool"
)

var filterOps = map[string][]FilterOp{
	kindOfText:   {FilterContains, FilterNotContains, FilterEquals, FilterNotEquals, FilterStartsWith, FilterEndsWith, FilterEmpty, FilterNotEmpty},
	kindOfNumber: {FilterEquals, FilterNotEquals, FilterLess, FilterLessEq, FilterGreater, FilterGreaterEq, FilterBetween},
	kindOfDate:   {FilterEquals, FilterNotEquals, FilterLess, FilterLessEq, FilterGreater, FilterGreaterEq, FilterBetween, FilterEmpty, FilterNotEmpty},
	kindOfBool:   {FilterEquals},
}

// Znaki porównań są takie same w każdym języku; słowa pochodzą z katalogu komunikatów.
var filterGlyphs = map[FilterOp]string{
	FilterLess: "<", FilterLessEq: "≤", FilterGreater: ">", FilterGreaterEq: "≥",
}

func fieldKind(t reflect.Type) string {
	t = valueType(t)
	switch _, num := showable(t); {
	case t == timeType:
		return kindOfDate
	case num:
		return kindOfNumber
	case t.Kind() == reflect.Bool:
		return kindOfBool
	}
	return kindOfText
}

func needsValue(op FilterOp) bool { return op != FilterEmpty && op != FilterNotEmpty }

// SetFilter puts a condition on a field, in place of the one the field had, and goes back to the first
// page. value and to follow the rules given at Filter.
func (t *Grid[R]) SetFilter(field string, op FilterOp, value any, to ...any) {
	f := Filter{Field: field, Op: op, Value: value}
	if len(to) > 0 {
		f.To = to[0]
	}
	t.b.setFilter(f)
}

// ClearFilter removes the condition on a field; with no field given it removes every condition.
func (t *Grid[R]) ClearFilter(fields ...string) {
	if len(fields) == 0 {
		t.b.filters, t.b.filterOp = nil, nil
	}
	for _, field := range fields {
		t.b.dropFilter(field)
	}
	t.b.filterErr, t.b.page, t.b.loaded = nil, 1, false
}

// Filters returns the conditions of the grid.
func (t *Grid[R]) Filters() []Filter { return slices.Clone(t.b.filters) }

func (st *browseState) dropFilter(field string) {
	st.filters = slices.DeleteFunc(st.filters, func(f Filter) bool { return f.Field == field })
}

func (st *browseState) setFilter(f Filter) {
	st.dropFilter(f.Field)
	st.filters = append(st.filters, f)
	st.page, st.loaded = 1, false
}

func (st *browseState) filterOf(field string) (Filter, bool) {
	for _, f := range st.filters {
		if f.Field == field {
			return f, true
		}
	}
	return Filter{}, false
}

// asDecimal zamienia dowolne pole liczbowe na liczbę dziesiętną do porównań.
func asDecimal(v reflect.Value) Decimal {
	switch x := v.Interface().(type) {
	case Decimal:
		return x
	}
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return NewDecimal(v.Int(), 0)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return NewDecimal(int64(v.Uint()), 0)
	}
	d, _ := ParseDecimal(strconv.FormatFloat(v.Float(), 'f', -1, 64))
	return d
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// dayOf obcina czas do dnia: warunki na datach dotyczą dni, także gdy pole ma godzinę.
func dayOf(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// matches mówi, czy wartość pola spełnia warunek (tabela z wierszami w pamięci).
func matches(v reflect.Value, f Filter) bool {
	v, ok := filled(v)
	if !ok {
		return f.Op == FilterEmpty // pusta komórka spełnia tylko warunek „pusta”
	}
	switch fieldKind(v.Type()) {
	case kindOfBool:
		want, ok := f.Value.(bool)
		return !ok || v.Bool() == want
	case kindOfNumber:
		order := func(limit any) (int, bool) {
			d, ok := limit.(Decimal)
			return asDecimal(v).Cmp(d), ok
		}
		return compares(f, order)
	case kindOfDate:
		t := v.Interface().(time.Time)
		switch f.Op {
		case FilterEmpty:
			return t.IsZero()
		case FilterNotEmpty:
			return !t.IsZero()
		}
		order := func(limit any) (int, bool) {
			d, ok := limit.(time.Time)
			return dayOf(t).Compare(dayOf(d)), ok
		}
		return !t.IsZero() && compares(f, order)
	}
	text := v.String()
	if s, ok := recordText(v); ok {
		text = s
	}
	text = strings.ToLower(text)
	want, _ := f.Value.(string)
	want = strings.ToLower(want)
	switch f.Op {
	case FilterContains:
		return strings.Contains(text, want)
	case FilterNotContains:
		return !strings.Contains(text, want)
	case FilterEquals:
		return text == want
	case FilterNotEquals:
		return text != want
	case FilterStartsWith:
		return strings.HasPrefix(text, want)
	case FilterEndsWith:
		return strings.HasSuffix(text, want)
	case FilterEmpty:
		return strings.TrimSpace(text) == ""
	case FilterNotEmpty:
		return strings.TrimSpace(text) != ""
	}
	return true
}

// compares rozstrzyga porównania i zakres; order porównuje pole z granicą (false: granicy nie podano).
func compares(f Filter, order func(limit any) (int, bool)) bool {
	c, ok := order(f.Value)
	switch f.Op {
	case FilterBetween:
		to, hasTo := order(f.To)
		return (!ok || c >= 0) && (!hasTo || to <= 0)
	case FilterEquals:
		return !ok || c == 0
	case FilterNotEquals:
		return !ok || c != 0
	case FilterLess:
		return !ok || c < 0
	case FilterLessEq:
		return !ok || c <= 0
	case FilterGreater:
		return !ok || c > 0
	case FilterGreaterEq:
		return !ok || c >= 0
	}
	return true
}

// parseFilterValue czyta tekst wpisany przez użytkownika według rodzaju pola; code to komunikat błędu.
func parseFilterValue(kind, text string, loc locale) (value any, code string) {
	text = strings.TrimSpace(text)
	switch kind {
	case kindOfNumber:
		d, err := loc.decimal(text)
		if err != nil {
			return nil, "bad-number"
		}
		return d, ""
	case kindOfDate:
		t, err := time.Parse("2006-01-02", text)
		if err != nil {
			return nil, "bad-date"
		}
		return t, ""
	case kindOfBool:
		return text == "true", ""
	}
	return text, ""
}

// showFilterValue to tekst, który trafia z powrotem do pola filtra, w zapisie kolumny (col może być nil).
func showFilterValue(v any, col *Node, loc locale) string {
	switch x := v.(type) {
	case string:
		return x
	case Decimal:
		return writeNumber(x.String(), col, loc)
	case time.Time:
		return x.Format("2006-01-02")
	case bool:
		return strconv.FormatBool(x)
	}
	return ""
}

// filterEvent przyjmuje warunek ze strony: {"field","op","value","to"}. Kolumna musi być widoczna i mieć
// filtr dozwolony przez formularz, a rodzaj warunku musi pasować do typu pola.
func filterEvent(rt *Runtime, n *Node, tb gridBinding, arg string) {
	readFilter(rt, n, tb, arg, rt.locale())
}

// readFilter czyta warunek, w którym liczby są zapisane według loc.
func readFilter(rt *Runtime, n *Node, tb gridBinding, arg string, loc locale) {
	var req struct{ Field, Op, Value, To string }
	if json.Unmarshal([]byte(arg), &req) != nil {
		return
	}
	st := tb.state()
	f, ok := tb.rowsValue().Type().Elem().FieldByName(req.Field)
	if !ok || !filterableField(rt, n, req.Field) {
		return
	}
	kind := fieldKind(f.Type)
	op := FilterOp(req.Op)
	if !slices.Contains(filterOps[kind], op) {
		return
	}
	if st.filterOp == nil {
		st.filterOp, st.filterErr, st.filterText = map[string]FilterOp{}, map[string]string{}, map[string][2]string{}
	}
	// Wybrany rodzaj warunku zostaje także wtedy, gdy wartości jeszcze nie ma.
	st.filterOp[req.Field] = op
	delete(st.filterErr, req.Field)
	clear := func() {
		st.dropFilter(req.Field)
		st.page, st.loaded = 1, false
	}
	if !needsValue(op) {
		st.setFilter(Filter{Field: req.Field, Op: op})
		return
	}
	filter := Filter{Field: req.Field, Op: op}
	bad := func(code string) {
		st.filterErr[req.Field] = rt.locale().msg(code)
		st.filterText[req.Field] = [2]string{req.Value, req.To}
	}
	if strings.TrimSpace(req.Value) != "" {
		v, code := parseFilterValue(kind, req.Value, loc)
		if code != "" {
			bad(code)
			return
		}
		filter.Value = v
	}
	if op == FilterBetween && strings.TrimSpace(req.To) != "" {
		v, code := parseFilterValue(kind, req.To, loc)
		if code != "" {
			bad(code)
			return
		}
		filter.To = v
	}
	if filter.Value == nil && filter.To == nil {
		clear() // puste pole zdejmuje warunek
		return
	}
	st.setFilter(filter)
}

// filterableField: kolumna pola jest widoczna i formularz pozwala ją filtrować.
func filterableField(rt *Runtime, grid *Node, field string) bool {
	return fieldAllows(rt, grid, field, "filterable")
}

// filterCell to to, co rysowanie musi wiedzieć o filtrze jednej kolumny.
type filterCell struct {
	kind      string
	op        FilterOp
	value, to string
	active    bool
	err       string
}

// renderFilter rysuje warunek kolumny w wierszu filtrów: rodzaj warunku i wartość.
func renderFilter(r *renderer, n *Node, field, label string, fc filterCell, enabled bool) {
	loc := r.st.loc()
	id := r.id(n) + "-filter-" + field
	r.tag("div", a("class", "sf-filter"), when(fc.active, a("data-active", "true")))
	if fc.kind == kindOfBool {
		r.tag("select", a("class", "sf-input sf-select"), a("id", id), a("data-sf-filter", field), a("data-sf-op", string(FilterEquals)),
			a("aria-label", loc.msg("filter")+": "+label), on("disabled", !enabled))
		for _, o := range [][2]string{{"", loc.msg("any")}, {"true", loc.msg("cell-yes")}, {"false", loc.msg("cell-no")}} {
			r.tag("option", a("value", o[0]), on("selected", fc.value == o[0]))
			r.esc(o[1])
			r.b.WriteString("</option>")
		}
		r.b.WriteString("</select></div>")
		return
	}
	r.tag("select", a("class", "sf-filter-op"), a("id", id+"-op"), a("data-sf-filter-op", field),
		a("aria-label", loc.msg("condition")+": "+label), on("disabled", !enabled))
	for _, op := range filterOps[fc.kind] {
		text := filterGlyphs[op]
		if text == "" {
			text = loc.msg("op-" + string(op))
		}
		r.tag("option", a("value", string(op)), on("selected", op == fc.op))
		r.esc(text)
		r.b.WriteString("</option>")
	}
	r.b.WriteString("</select>")
	typ, mode := "search", ""
	switch fc.kind {
	case kindOfDate:
		typ = "date"
	case kindOfNumber:
		typ, mode = "text", "decimal"
	}
	draw := func(suffix, attr, value, name string) {
		r.tag("input", a("type", typ), opt("inputmode", mode), a("class", "sf-input"), a("id", id+suffix), a(attr, field),
			a("value", value), a("aria-label", name+": "+label), on("disabled", !enabled),
			when(fc.err != "", a("aria-invalid", "true")), a("autocomplete", "off"), a("spellcheck", "false"))
	}
	input := func(suffix, attr, value, name string) {
		if fc.kind != kindOfDate {
			draw(suffix, attr, value, name)
			return
		}
		r.pickerBox(id+suffix, "date", enabled, func() { draw(suffix, attr, value, name) })
	}
	if needsValue(fc.op) {
		input("", "data-sf-filter", fc.value, loc.msg("filter"))
		if fc.op == FilterBetween {
			input("-to", "data-sf-filter-to", fc.to, loc.msg("filter-to"))
		}
	}
	if fc.err != "" {
		r.tag("div", a("class", "sf-error"), a("role", "alert"))
		r.esc(fc.err)
		r.b.WriteString("</div>")
	}
	r.b.WriteString("</div>")
}

// filterCellOf składa stan filtra kolumny: warunek przyjęty przez program albo to, co użytkownik wpisał
// i czego nie dało się odczytać.
func filterCellOf(st *browseState, kind, field string, col *Node, loc locale) filterCell {
	fc := filterCell{kind: kind, op: filterOps[kind][0]}
	if op, ok := st.filterOp[field]; ok {
		fc.op = op
	}
	if f, ok := st.filterOf(field); ok {
		fc.op, fc.active = f.Op, true
		fc.value, fc.to = showFilterValue(f.Value, col, loc), showFilterValue(f.To, col, loc)
	}
	if msg := st.filterErr[field]; msg != "" {
		fc.err = msg
		fc.value, fc.to = st.filterText[field][0], st.filterText[field][1]
	}
	return fc
}
