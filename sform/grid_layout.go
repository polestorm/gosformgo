package sform

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// Grid layout set by the user (ADR 0012, stage 4b): widths, visibility and order of columns.
// The form allows it with the resizable, hideable and movable attributes; the layout is a user setting,
// and order and filter are view state (ADR 0011 point 15).

const minColumnWidth, maxColumnWidth = 40, 1200

type gridLayout struct {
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

type gridView struct {
	Sort    []SortKey      `json:"sort,omitempty"`
	Filters []storedFilter `json:"filters,omitempty"`
}

var gridAbilities = []string{"sortable", "filterable", "resizable", "hideable", "movable"}

// gridSettable: a browse grid has something to set when the form allows anything from the list.
func gridSettable(n *Node) bool {
	if !isBrowse(n) || n.attrs["columns"].Raw == "program" { // one grid shows different tables (ADR 0068 point 5)
		return false
	}
	for _, able := range gridAbilities {
		if n.attrs[able].Raw == "true" {
			return true
		}
		for _, col := range gridColumns(n) {
			if col.attrs[able].Raw == "true" {
				return true
			}
		}
	}
	return false
}

// fieldAllows: the field's column is visible (according to the program) and the form gives it this capability.
func fieldAllows(rt *Runtime, grid *Node, field, able string) bool {
	cols := gridColumns(grid)
	for _, col := range cols {
		if col.attrs["field"].Raw == field {
			return columnAllows(grid, col, able) && rt.boolProp(col, "visible", true)
		}
	}
	return len(cols) == 0 && grid.attrs[able].Raw == "true" && slices.Contains(gridFields(rt, grid), field)
}

// gridFields are the fields of the grid's columns in the order from the file (or all row fields when there are no columns).
func gridFields(rt *Runtime, grid *Node) []string {
	var out []string
	cols := gridColumns(grid)
	for _, col := range cols {
		out = append(out, col.attrs["field"].Raw)
	}
	if len(cols) == 0 {
		rowType := rt.bound[grid.Key].ext.(gridBinding).rowsValue().Type().Elem()
		for i := range rowType.NumField() {
			if f := rowType.Field(i); f.IsExported() {
				if ok, _ := showable(f.Type); ok && f.Name != rowKey {
					out = append(out, f.Name)
				}
			}
		}
	}
	return out
}

// arrange puts the fields in the user's order: first those the user moved, then the rest as in the file.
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

// layoutEvent accepts a layout change from the page; it returns false when this is not a layout event.
func layoutEvent(rt *Runtime, n *Node, st *browseState, verb, rest string) bool {
	field, arg, _ := strings.Cut(rest, ":")
	fields := gridFields(rt, n)
	switch verb {
	case "width":
		if px, err := strconv.Atoi(arg); err == nil && fieldAllows(rt, n, field, "resizable") {
			if st.width == nil {
				st.width = map[string]int{}
			}
			st.width[field] = min(max(px, minColumnWidth), maxColumnWidth)
		}
	case "hide":
		// The last visible column cannot be hidden.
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
		to := len(order) - 1 // "move" without a target: to the end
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

// keepGrid hands over what the grid wants to remember: the layout and the view state.
func keepGrid(rt *Runtime, n *Node, b *binding) (layout, view any) {
	if !gridSettable(n) {
		return nil, nil
	}
	st := b.ext.(gridBinding).state()
	lay := gridLayout{Order: st.order, Width: st.width}
	for f := range st.hidden {
		lay.Hidden = append(lay.Hidden, f)
	}
	slices.Sort(lay.Hidden)
	if len(lay.Order)+len(lay.Hidden)+len(lay.Width) > 0 {
		layout = lay
	}
	v := gridView{Sort: st.sort}
	loc := locale{} // the notation does not depend on the language, because the user can change it
	for _, f := range st.filters {
		v.Filters = append(v.Filters, storedFilter{f.Field, string(f.Op), showFilterValue(f.Value, nil, loc), showFilterValue(f.To, nil, loc)})
	}
	return layout, v
}

// restoreGrid restores the layout and the view state; without a layout it returns to the one from the file. The saved
// state may have been made for another version of the form, so everything goes through the same checks as page events.
func restoreGrid(rt *Runtime, n *Node, b *binding, layout, view json.RawMessage) {
	if !gridSettable(n) {
		return
	}
	tb := b.ext.(gridBinding)
	st := tb.state()
	var lay gridLayout
	json.Unmarshal(layout, &lay)
	fields := gridFields(rt, n)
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
	var v gridView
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

// renderColumnsMenu draws the column list: visibility and order, also from the keyboard.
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
