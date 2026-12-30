package sform

import (
	"fmt"
	"strconv"
	"time"
)

// A deadline on a date (ADR 0056 point 5): duedays="14" says that the date is a deadline, and how many days before it
// to warn. After the field stands how much is left („za 3 dni” "in 3 days", „termin jutro” "due tomorrow") or by how
// much the deadline has passed, with a tone: a warning within the window of duedays days, an error after the deadline.
// The day is counted by the library's clock (clock), so the preview in tests is fixed.

// dueNote gives the text and tone of the deadline; an empty text when the field is empty or the element has no
// duedays.
func dueNote(n *Node, value string, loc locale) (string, string) {
	raw, ok := n.attrs["duedays"]
	if !ok || value == "" {
		return "", ""
	}
	t, ok := readDate(value, n)
	if !ok || t.IsZero() {
		return "", ""
	}
	window, _ := strconv.Atoi(raw.Raw)
	return dueText(t, window, loc)
}

// dueText computes the text and tone of deadline t with a warning window of window days; shared by the field and
// the grid column.
func dueText(t time.Time, window int, loc locale) (string, string) {
	now := loc.today()
	day := func(t time.Time) int {
		y, m, d := t.Date()
		return int(time.Date(y, m, d, 12, 0, 0, 0, time.UTC).Unix() / 86400)
	}
	left := day(t) - day(now)
	tone := "neutral"
	switch {
	case left < 0:
		tone = "danger"
	case left <= window:
		tone = "warning"
	}
	switch {
	case left == 0:
		return loc.msg("due-today"), tone
	case left == 1:
		return loc.msg("due-tomorrow"), tone
	case left > 1:
		return fmt.Sprintf(loc.msg("due-in"), left), tone
	case left == -1:
		return loc.msg("due-late-one"), tone
	}
	return fmt.Sprintf(loc.msg("due-late"), -left), tone
}

func (r *renderer) due(n *Node, value string) (string, string) { return dueNote(n, value, r.st.loc()) }

func (t *texter) due(n *Node, value string) (string, string) { return dueNote(n, value, t.st.loc()) }

// cellDue gives the deadline text of a grid cell: a column type="date" with duedays and a row field with a date
// (ADR 0056 step 6).
func (rt *Runtime) cellDue(grid *Node, row int, field string) (string, string) {
	col := columnOf(grid, field)
	if col == nil || len(col.Children) != 1 {
		return "", ""
	}
	ed := col.Children[0]
	raw, ok := ed.attrs["duedays"]
	if !ok {
		return "", ""
	}
	v, ok := filled(rt.bound[grid.Key].ext.(gridBinding).rowsValue().Index(row).FieldByName(field))
	if !ok {
		return "", ""
	}
	t, ok := v.Interface().(time.Time)
	if !ok || t.IsZero() {
		return "", ""
	}
	window, _ := strconv.Atoi(raw.Raw)
	return dueText(t, window, rt.locale())
}

// gridDue is cellDue for a preview without a program: there is no deadline there.
func gridDue(st any, grid *Node, row int, field string) (string, string) {
	if rt, ok := st.(*Runtime); ok {
		return rt.cellDue(grid, row, field)
	}
	return "", ""
}
