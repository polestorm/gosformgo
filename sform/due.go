package sform

import (
	"fmt"
	"strconv"
	"time"
)

// Termin na dacie (ADR 0056 pkt 5): duedays="14" mówi, że data jest terminem, i ile dni przed nim ostrzegać. Za polem
// stoi, ile zostało („za 3 dni”, „termin jutro”) albo o ile termin minął, z tonem: ostrzeżenie w oknie duedays dni,
// błąd po terminie. Dzień liczy zegar biblioteki (clock), więc podgląd w testach jest stały.

// dueNote daje napis i ton terminu; pusty napis, gdy pole jest puste albo element nie ma duedays.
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

// dueText liczy napis i ton terminu t przy oknie ostrzeżenia window dni; wspólne dla pola i kolumny tabeli.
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

// cellDue daje napis terminu komórki tabeli: kolumna type="date" z duedays i pole wiersza z datą (ADR 0056 krok 6).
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

// gridDue to cellDue dla podglądu bez programu: tam terminu nie ma.
func gridDue(st any, grid *Node, row int, field string) (string, string) {
	if rt, ok := st.(*Runtime); ok {
		return rt.cellDue(grid, row, field)
	}
	return "", ""
}
