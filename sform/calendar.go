package sform

import (
	_ "embed"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Element <calendar>: plan miesiąca, czyli siatka dni z wpisami. Samą datę wybiera <date>.

//go:embed assets/calendar.css
var calendarCSS string

//go:embed assets/calendar.js
var calendarJS string

// Calendar is the program side of <calendar>. R is the record: a struct with a field for every column, a
// time.Time field tagged `sform:"date"` with the day of the entry and, optionally, a time.Time field tagged
// `sform:"until"` with its last day. A record without a date is not shown. A date with a time of day other
// than midnight shows the time before the text.
type Calendar[R any] struct {
	Rows     []R
	Selected int       // index in Rows of the selected entry, -1 when none
	Month    time.Time // any moment in the month on screen; zero means the current month
	Day      time.Time // the chosen day, at midnight; zero when none
	Control

	st calendarState
}

type calendarState struct {
	date, until int // numery pól zapisu; until to -1, gdy zapis trwa jeden dzień
	now         func() time.Time
}

// Current returns the selected record, or nil when none is selected.
func (c *Calendar[R]) Current() *R {
	if c.Selected < 0 || c.Selected >= len(c.Rows) {
		return nil
	}
	return &c.Rows[c.Selected]
}

// Select selects the record and shows its month; -1 clears the selection.
func (c *Calendar[R]) Select(row int) {
	c.Selected = -1
	if row < 0 || row >= len(c.Rows) {
		return
	}
	c.Selected = row
	if d := c.rowsValue().Index(row).Field(c.st.date).Interface().(time.Time); !d.IsZero() {
		c.GoTo(d)
	}
}

// GoTo chooses the day and shows its month.
func (c *Calendar[R]) GoTo(day time.Time) {
	y, m, d := day.Date()
	c.Day = time.Date(y, m, d, 0, 0, 0, 0, time.Local)
	c.Month = c.Day
}

// OnDay returns the indexes in Rows of the entries of the day.
func (c *Calendar[R]) OnDay(day time.Time) []int {
	return calendarEntries(c, dayNumber(day), dayNumber(day))[dayNumber(day)]
}

func (c *Calendar[R]) rowsValue() reflect.Value     { return reflect.ValueOf(&c.Rows).Elem() }
func (c *Calendar[R]) selected() *int               { return &c.Selected }
func (c *Calendar[R]) control() *Control            { return &c.Control }
func (c *Calendar[R]) view() (month, day time.Time) { return c.Month, c.Day }
func (c *Calendar[R]) goTo(month time.Time)         { c.Month = month }
func (c *Calendar[R]) choose(day time.Time)         { c.GoTo(day) }
func (c *Calendar[R]) state() *calendarState        { return &c.st }

// calendarBinding to to, co wiązanie musi wiedzieć o Calendar[R] bez znajomości R.
type calendarBinding interface {
	rowsValue() reflect.Value
	selected() *int
	control() *Control
	view() (month, day time.Time)
	goTo(month time.Time)
	choose(day time.Time)
	state() *calendarState
}

func init() {
	register("calendar", &element{
		doc: "A month plan: a grid of days with the entries the program gives.",
		docs: map[string]string{
			"onday":     "The procedure called when the user points to another day.",
			"ondayopen": "The procedure called when the user opens a day with Enter or a double click, usually to add an entry.",
			"onmonth":   "The procedure called when the month changes, so the program can load its entries.",
			"onselect":  "The procedure called when the user selects an entry; it gets its number in the rows.",
			"onopen":    "The procedure called when the user opens an entry with Enter or a double click; it gets its number in the rows.",
		},
		attrs: attrs(stateAttrs, map[string]attrSpec{
			"name": required(name), "caption": textRef, "enabled": lock(boolRef),
			"onselect": event, "onopen": event, "onday": event, "ondayopen": event, "onmonth": event,
		}),
		children: []string{"column"},
		flow:     true, leaf: true, rowScope: true, plainEvents: []string{"onday", "ondayopen", "onmonth"},
		check:     func(p *parser, n *Node) { listColumns(p, n) },
		rowFields: "Date time.Time `sform:\"date\"`\n",
		bindField: bindCalendar,
		preview:   previewCalendarField,
		fieldType: func(c Contract, name string) string { return "sform.Calendar[" + c.FormName + name + "Row]" },
		init:      func(b *binding, n *Node, s staticState) { *b.ext.(calendarBinding).selected() = -1 },
		event:     calendarEvent,
		render:    renderCalendar, drawText: textCalendar,
		css: calendarCSS, js: calendarJS,
	})
}

func bindCalendar(field reflect.Value, name string, c Contract) (*binding, string) {
	want := columnNames(c, name)
	missing := fmt.Sprintf("missing field: %s sform.Calendar[R], where the record struct R has a time.Time field tagged `sform:\"date\"` and the fields: %s",
		name, strings.Join(want, ", "))
	if !field.IsValid() || !field.CanAddr() {
		return nil, missing
	}
	cal, ok := field.Addr().Interface().(calendarBinding)
	if !ok {
		return nil, missing
	}
	rec, st := cal.rowsValue().Type().Elem(), cal.state()
	if !showsFields(rec, want) {
		return nil, missing
	}
	st.date, st.until = taggedField(rec, "date"), taggedField(rec, "until")
	if st.date < 0 || rec.Field(st.date).Type != timeType || (st.until >= 0 && rec.Field(st.until).Type != timeType) {
		return nil, missing
	}
	if st.now == nil {
		st.now = clock
	}
	return &binding{ctl: cal.control(), ext: cal}, ""
}

// dayNo to numer dnia w kalendarzu; liczy się data zapisana w wartości, nie jej strefa.
type dayNo int

const secondsOfDay = 24 * 60 * 60

func dayNumber(t time.Time) dayNo {
	y, m, d := t.Date()
	return dayNo(floorDiv(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix(), secondsOfDay))
}

func floorDiv(a, b int64) int64 {
	if a < 0 {
		return (a - b + 1) / b
	}
	return a / b
}

func (d dayNo) time() time.Time { return time.Unix(int64(d)*secondsOfDay, 0).UTC() }

// monday to poniedziałek tygodnia, do którego należy dzień.
func (d dayNo) monday() dayNo { return d - dayNo((int(d.time().Weekday())+6)%7) }

// calendarEntries rozkłada zapisy na dni od–do; w dniu zostaje kolejność z Rows.
func calendarEntries(c calendarBinding, from, to dayNo) map[dayNo][]int {
	rows, st, out := c.rowsValue(), c.state(), map[dayNo][]int{}
	for i := range rows.Len() {
		start, end := entryDays(rows.Index(i), st)
		for d := max(start, from); d <= min(end, to); d++ {
			out[d] = append(out[d], i)
		}
	}
	return out
}

// entryDays: pierwszy i ostatni dzień wpisu; bez daty zakres jest pusty, a koniec przed początkiem się nie liczy.
func entryDays(row reflect.Value, st *calendarState) (first, last dayNo) {
	start := row.Field(st.date).Interface().(time.Time)
	if start.IsZero() {
		return 1, 0
	}
	first = dayNumber(start)
	last = first
	if st.until >= 0 {
		if end := row.Field(st.until).Interface().(time.Time); !end.IsZero() {
			last = max(first, dayNumber(end))
		}
	}
	return first, last
}

// calendarEvent: month:-1, month:1 i month:0 (dziś) zmieniają miesiąc, day:<data> wskazuje dzień,
// dayopen:<data> go otwiera, select:<numer> i open:<numer> dotyczą wpisu.
func calendarEvent(rt *Runtime, n *Node, b *binding, arg string) {
	c := b.ext.(calendarBinding)
	verb, rest, _ := strings.Cut(arg, ":")
	call := func(key string, args ...reflect.Value) {
		if h, ok := n.attrs[key]; ok {
			rt.method(h.Raw).Call(args)
		}
	}
	rt.force[n.Key] = true
	before, dayBefore := c.view()
	before = shownMonth(before, c)
	moved := func() {
		if now, _ := c.view(); monthStart(shownMonth(now, c)) != monthStart(before) {
			call("onmonth")
		}
	}
	switch verb {
	case "month":
		step, err := strconv.Atoi(rest)
		if err != nil || step < -1 || step > 1 {
			return
		}
		to := monthStart(c.state().now())
		if step != 0 {
			to = monthStart(before).AddDate(0, step, 0)
		}
		if to.Year() < 1 || to.Year() > 9999 {
			return
		}
		c.goTo(to)
		moved()
	case "day", "dayopen":
		day, err := time.ParseInLocation("2006-01-02", rest, time.Local)
		if err != nil || day.Year() < 1 {
			return
		}
		c.choose(day)
		moved()
		if dayBefore.IsZero() || dayNumber(dayBefore) != dayNumber(day) {
			call("onday")
		}
		if verb == "dayopen" {
			call("ondayopen")
		}
	case "select", "open":
		i, err := strconv.Atoi(rest)
		inRange := func() bool { return i >= 0 && i < c.rowsValue().Len() }
		if err != nil || !inRange() {
			return
		}
		if *c.selected() != i {
			*c.selected() = i
			call("onselect", reflect.ValueOf(i))
		}
		if verb == "open" && inRange() { // onselect mogło podmienić listę
			call("onopen", reflect.ValueOf(i))
		}
	}
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
}

func shownMonth(month time.Time, c calendarBinding) time.Time {
	if month.IsZero() {
		return c.state().now()
	}
	return month
}

func renderCalendar(r *renderer, n *Node, c ctx) {
	loc := r.st.loc()
	visible, enabled := r.st.boolProp(n, "visible", true), r.st.boolProp(n, "enabled", true)
	r.snap.clickable[n.Key] = c.shown && visible && enabled
	// Podgląd pliku bez programu ma stały miesiąc, żeby ten sam plik dawał zawsze ten sam HTML.
	month := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	chosen, today := dayNo(-1<<40), dayNo(-1<<40)
	var cal calendarBinding
	if rt, ok := r.st.(*Runtime); ok {
		cal = rt.bound[n.Key].ext.(calendarBinding)
		m, d := cal.view()
		month, today = shownMonth(m, cal), dayNumber(cal.state().now())
		if !d.IsZero() {
			chosen = dayNumber(d)
		}
	}
	first := dayNumber(monthStart(month))
	last := dayNumber(monthStart(month).AddDate(0, 1, -1))
	from, to := first.monday(), last.monday()+6
	var entries map[dayNo][]int
	var fields []string
	if cal != nil {
		entries = calendarEntries(cal, from, to)
		fields = calendarFields(n, cal)
	}

	_, opens := n.attrs["onopen"]
	_, dayOpens := n.attrs["ondayopen"]
	r.tag("div", a("class", "sf-grid-wrap sf-calendar"), a("data-sf-node", n.Key), a("data-sf-calendar", n.Key), a("data-sf-month", month.Format("2006-01")),
		on("data-sf-opens", opens), on("data-sf-dayopens", dayOpens), on("inert", !enabled), on("hidden", !visible))
	title := loc.msg("month-"+strconv.Itoa(int(month.Month()))) + " " + strconv.Itoa(month.Year())
	r.tag("div", a("class", "sf-calendar-head"))
	if caption := r.text(n, "caption"); caption != "" {
		r.tag("strong")
		r.esc(caption)
		r.b.WriteString("</strong>")
	}
	r.tag("span", a("class", "sf-calendar-month"), a("id", r.id(n)+"-month"), a("aria-live", "polite"))
	r.esc(title)
	r.b.WriteString("</span>")
	for _, nav := range [][3]string{{"-1", "‹", "prev-month"}, {"0", loc.msg("today"), "today"}, {"1", "›", "next-month"}} {
		r.tag("button", a("type", "button"), a("class", "sf-button"), a("id", r.id(n)+"-"+nav[2]), a("data-sf-step", nav[0]), a("aria-label", loc.msg(nav[2])))
		r.esc(nav[1])
		r.b.WriteString("</button>")
	}
	r.end("div")

	r.scrollArea(n, func() {
		r.tag("table", a("role", "grid"), a("aria-labelledby", r.id(n)+"-month"))
		r.b.WriteString("<thead><tr>")
		for i := range 7 {
			r.tag("th", a("scope", "col"))
			r.esc(loc.msg("weekday-" + strconv.Itoa(i+1)))
			r.b.WriteString("</th>")
		}
		r.b.WriteString("</tr></thead>\n<tbody>\n")
		// Klawiaturą wchodzi się na wskazany dzień, a gdy go nie widać, na dzisiejszy albo pierwszy miesiąca.
		enter := first
		for _, d := range []dayNo{today, chosen} {
			if d >= first && d <= last {
				enter = d
			}
		}
		for d := from; d <= to; d++ {
			if (d-from)%7 == 0 {
				r.b.WriteString("<tr>")
			}
			iso, class := d.time().Format("2006-01-02"), "sf-day"
			if d < first || d > last {
				class += " sf-outside"
			}
			if d == chosen {
				class += " sf-selected"
			}
			tab := "-1"
			if d == enter {
				tab = "0"
			}
			r.tag("td", a("class", class), a("data-sf-day", iso), a("id", r.id(n)+"-day-"+iso), a("tabindex", tab),
				a("aria-selected", strconv.FormatBool(d == chosen)), when(d == today, a("aria-current", "date")))
			r.tag("span", a("class", "sf-day-no"))
			r.b.WriteString(strconv.Itoa(d.time().Day()) + "</span>")
			for _, i := range entries[d] {
				text := entryText(cal, i, d, fields, loc)
				picked := i == *cal.selected()
				r.tag("button", a("type", "button"), a("class", map[bool]string{false: "sf-entry", true: "sf-entry sf-selected"}[picked]),
					a("id", fmt.Sprintf("%s-%s-%d", r.id(n), iso, i)), a("data-sf-entry", strconv.Itoa(i)), a("title", text), when(picked, a("aria-pressed", "true")))
				r.esc(text)
				r.b.WriteString("</button>")
			}
			r.b.WriteString("</td>")
			if (d-from)%7 == 6 {
				r.b.WriteString("</tr>\n")
			}
		}
		r.b.WriteString("</tbody>\n")
		r.end("table")
	})
	r.end("div")
}

// entryText: godzina (tylko w pierwszym dniu) i niepuste kolumny wpisu.
func entryText(c calendarBinding, i int, d dayNo, fields []string, loc locale) string {
	row := c.rowsValue().Index(i)
	var parts []string
	start := row.Field(c.state().date).Interface().(time.Time)
	if dayNumber(start) == d && (start.Hour() != 0 || start.Minute() != 0) {
		parts = append(parts, start.Format("15:04"))
	}
	for _, f := range fields {
		if text := lookupField(row, f, loc); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}

// calendarFields to pola kolumn; bez kolumn pierwsze pole zapisu, które nie jest datą wpisu.
func calendarFields(n *Node, c calendarBinding) []string {
	return recordFields(n, c.rowsValue().Type().Elem(), c.state().date, c.state().until)
}

// textCalendar: miesiąc jako siatka tygodni; w dniu jego numer i pierwszy zapis, a przy większej liczbie „+n”.
func textCalendar(t *texter, n *Node, w int, c textCtx) block {
	loc := t.st.loc()
	month := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var cal calendarBinding
	if rt, ok := t.st.(*Runtime); ok {
		cal = rt.bound[n.Key].ext.(calendarBinding)
		m, _ := cal.view()
		month = shownMonth(m, cal)
	}
	first := dayNumber(monthStart(month))
	last := dayNumber(monthStart(month).AddDate(0, 1, -1))
	from, to := first.monday(), last.monday()+6
	var entries map[dayNo][]int
	var fields []string
	if cal != nil {
		entries, fields = calendarEntries(cal, from, to), calendarFields(n, cal)
	}
	var head []string
	for i := range 7 {
		head = append(head, loc.msg("weekday-"+strconv.Itoa(i+1)))
	}
	var rows [][]string
	for d := from; d <= to; d++ {
		if (d-from)%7 == 0 {
			rows = append(rows, nil)
		}
		text := ""
		if d >= first && d <= last {
			text = strconv.Itoa(d.time().Day())
			if list := entries[d]; len(list) > 0 {
				text += " " + entryText(cal, list[0], d, fields, loc)
				if len(list) > 1 {
					text += " +" + strconv.Itoa(len(list)-1)
				}
			}
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], text)
	}
	title := loc.msg("month-"+strconv.Itoa(int(month.Month()))) + " " + strconv.Itoa(month.Year())
	if caption := t.text(n, "caption"); caption != "" {
		title = caption + " " + t.g.bullet + " " + title
	}
	// Dni mają równe kolumny, jak na stronie: każdą wyrównuje się do szerokości siódmej części miejsca.
	day := max((w-1)/7-3, 2)
	for j := range head {
		head[j] = t.pad(t.cut(head[j], day), day)
	}
	// Numer dnia zostaje zawsze; zapis skraca się, a gdy na niego nie ma miejsca, zostaje po nim gwiazdka.
	for _, week := range rows {
		for j, text := range week {
			if cells(text) <= day {
				continue
			}
			no, rest, _ := strings.Cut(text, " ")
			if room := day - cells(no) - 1; room > cells(t.g.more) {
				week[j] = no + " " + t.cut(rest, room)
			} else {
				week[j] = no + "*"
			}
		}
	}
	out := t.tabulate(head, rows, nil, "", w, func(i, j, width int) string { return t.cut(rows[i][j], width) })
	return append(block{t.cut(title, w)}, out...)
}
