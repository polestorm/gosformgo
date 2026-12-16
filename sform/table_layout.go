package sform

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// Układ tabeli ustawiany przez użytkownika (ADR 0012, etap 4b): szerokości, widoczność i kolejność kolumn.
// Formularz pozwala na to atrybutami resizable, hideable i movable; układ jest ustawieniem użytkownika,
// a porządek i filtr stanem widoku (ADR 0011 pkt 15).

const minColumnWidth, maxColumnWidth = 40, 1200

type tableLayout struct {
	Order  []string       `json:"order,omitempty"`
	Hidden []string       `json:"hidden,omitempty"`
	Width  map[string]int `json:"width,omitempty"`
}

type storedFilter struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	Value string `json:"value,omitempty"`
	To    string `json:"to,omitempty"`
}

type tableView struct {
	Sort    []SortKey      `json:"sort,omitempty"`
	Filters []storedFilter `json:"filters,omitempty"`
}

var tableAbilities = []string{"sortable", "filterable", "resizable", "hideable", "movable"}

// tableSettable: w tabeli przeglądowej jest co ustawić, gdy formularz pozwala na cokolwiek z listy.
func tableSettable(n *Node) bool {
	if !isBrowse(n) {
		return false
	}
	for _, able := range tableAbilities {
		if n.attrs[able].Raw == "true" {
			return true
		}
		for _, col := range tableColumns(n) {
			if col.attrs[able].Raw == "true" {
				return true
			}
		}
	}
	return false
}

// fieldAllows: kolumna pola jest widoczna (według programu) i formularz daje jej tę możliwość.
func fieldAllows(rt *Runtime, table *Node, field, able string) bool {
	cols := tableColumns(table)
	for _, col := range cols {
		if col.attrs["field"].Raw == field {
			return columnAllows(table, col, able) && rt.boolProp(col, "visible", true)
		}
	}
	return len(cols) == 0 && table.attrs[able].Raw == "true" && slices.Contains(tableFields(rt, table), field)
}

// tableFields to pola kolumn tabeli w kolejności z pliku (albo wszystkie pola wiersza, gdy kolumn nie ma).
func tableFields(rt *Runtime, table *Node) []string {
	var out []string
	cols := tableColumns(table)
	for _, col := range cols {
		out = append(out, col.attrs["field"].Raw)
	}
	if len(cols) == 0 {
		rowType := rt.bound[table.Key].ext.(tableBinding).rowsValue().Type().Elem()
		for i := range rowType.NumField() {
			if f := rowType.Field(i); f.IsExported() {
				if ok, _ := showable(f.Type); ok {
					out = append(out, f.Name)
				}
			}
		}
	}
	return out
}

// arrange ustawia pola w kolejności użytkownika: najpierw te, które przestawił, potem reszta jak w pliku.
func arrange(order, fields []string) []string {
	var out []string
	for _, f := range order {
		if slices.Contains(fields, f) && !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	for _, f := range fields {
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

// layoutEvent przyjmuje ze strony zmianę układu; zwraca false, gdy to nie jest zdarzenie układu.
func layoutEvent(rt *Runtime, n *Node, st *browseState, verb, rest string) bool {
	field, arg, _ := strings.Cut(rest, ":")
	fields := tableFields(rt, n)
	switch verb {
	case "width":
		if px, err := strconv.Atoi(arg); err == nil && fieldAllows(rt, n, field, "resizable") {
			if st.width == nil {
				st.width = map[string]int{}
			}
			st.width[field] = min(max(px, minColumnWidth), maxColumnWidth)
		}
	case "hide":
		// Ostatniej widocznej kolumny nie da się ukryć.
		left := 0
		for _, f := range fields {
			if !st.hidden[f] {
				left++
			}
		}
		if left > 1 && fieldAllows(rt, n, field, "hideable") {
			if st.hidden == nil {
				st.hidden = map[string]bool{}
			}
			st.hidden[field] = true
		}
	case "show":
		delete(st.hidden, field)
	case "move", "shift":
		if !fieldAllows(rt, n, field, "movable") {
			break
		}
		order := arrange(st.order, fields)
		from := slices.Index(order, field)
		to := len(order) - 1 // "move" bez celu: na koniec
		if verb == "shift" {
			step, _ := strconv.Atoi(arg)
			to = from + min(max(step, -1), 1)
		} else if at := slices.Index(order, arg); at >= 0 {
			to = at
		}
		if to < 0 || to >= len(order) || to == from {
			break
		}
		order = slices.Delete(order, from, from+1)
		st.order = slices.Insert(order, to, field)
	default:
		return false
	}
	return true
}

// keepTable oddaje to, co tabela chce zapamiętać: układ i stan widoku.
func keepTable(rt *Runtime, n *Node, b *binding) (layout, view any) {
	if !tableSettable(n) {
		return nil, nil
	}
	st := b.ext.(tableBinding).state()
	lay := tableLayout{Order: st.order, Width: st.width}
	for f := range st.hidden {
		lay.Hidden = append(lay.Hidden, f)
	}
	slices.Sort(lay.Hidden)
	if len(lay.Order)+len(lay.Hidden)+len(lay.Width) > 0 {
		layout = lay
	}
	v := tableView{Sort: st.sort}
	loc := locale{} // zapis nie zależy od języka, bo użytkownik może go zmienić
	for _, f := range st.filters {
		v.Filters = append(v.Filters, storedFilter{f.Field, string(f.Op), showFilterValue(f.Value, nil, loc), showFilterValue(f.To, nil, loc)})
	}
	return layout, v
}

// restoreTable przywraca układ i stan widoku; bez układu wraca do tego z pliku. Zapis mógł powstać dla
// innej wersji formularza, więc wszystko przechodzi te same sprawdzenia co zdarzenia ze strony.
func restoreTable(rt *Runtime, n *Node, b *binding, layout, view json.RawMessage) {
	if !tableSettable(n) {
		return
	}
	tb := b.ext.(tableBinding)
	st := tb.state()
	var lay tableLayout
	json.Unmarshal(layout, &lay)
	fields := tableFields(rt, n)
	st.order, st.hidden, st.width = nil, nil, nil
	for _, f := range lay.Order {
		if slices.Contains(fields, f) {
			st.order = append(st.order, f)
		}
	}
	for _, f := range lay.Hidden {
		layoutEvent(rt, n, st, "hide", f)
	}
	for f, px := range lay.Width {
		layoutEvent(rt, n, st, "width", f+":"+strconv.Itoa(px))
	}
	if view == nil {
		return
	}
	var v tableView
	if json.Unmarshal(view, &v) != nil {
		return
	}
	if len(v.Sort) > 0 && fieldAllows(rt, n, v.Sort[0].Field, "sortable") {
		st.sort = v.Sort[:1]
	}
	st.filters = nil
	for _, f := range v.Filters {
		arg, _ := json.Marshal(f)
		readFilter(rt, n, tb, string(arg), locale{})
	}
	st.page, st.loaded = 1, false
}

// renderColumnsMenu rysuje listę kolumn: widoczność i kolejność, także z klawiatury.
func renderColumnsMenu(r *renderer, n *Node, fields []string, label map[string]string, hide, move, hidden map[string]bool, enabled bool) {
	loc := r.st.loc()
	r.tag("details", a("class", "sf-columns"), a("data-sf-columns", ""))
	r.tag("summary", a("class", "sf-button"))
	r.esc(loc.msg("columns"))
	r.b.WriteString("</summary>")
	r.tag("ul")
	for i, f := range fields {
		r.tag("li")
		r.tag("label")
		r.tag("input", a("type", "checkbox"), a("data-sf-colshow", f), on("checked", !hidden[f]), on("disabled", !enabled || !hide[f]))
		r.esc(" " + label[f])
		r.b.WriteString("</label>")
		if move[f] {
			for _, d := range [][3]string{{"-1", "↑", "move-up"}, {"1", "↓", "move-down"}} {
				edge := (d[0] == "-1" && i == 0) || (d[0] == "1" && i == len(fields)-1)
				r.tag("button", a("type", "button"), a("class", "sf-button"), a("data-sf-shift", f+":"+d[0]),
					a("aria-label", loc.msg(d[2])+": "+label[f]), on("disabled", !enabled || edge))
				r.b.WriteString(d[1] + "</button>")
			}
		}
		r.b.WriteString("</li>")
	}
	r.b.WriteString("</ul></details>")
}
