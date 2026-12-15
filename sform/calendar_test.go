package sform

import (
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

type auditRow struct {
	Title string
	Place string
	From  time.Time `sform:"date"`
	To    time.Time `sform:"until"`
}

type calendarTarget struct {
	Plan     Calendar[auditRow]
	log      []string
	off      bool
	swapRows bool
}

func (f *calendarTarget) On() bool { return !f.off }
func (f *calendarTarget) PlanSelect(row int) {
	f.log = append(f.log, "select "+f.Plan.Rows[row].Title)
	if f.swapRows {
		f.Plan.Rows = nil
	}
}
func (f *calendarTarget) PlanOpen(row int) { f.log = append(f.log, "open "+f.Plan.Rows[row].Title) }
func (f *calendarTarget) DayChange()       { f.log = append(f.log, "day "+f.Plan.Day.Format("01-02")) }
func (f *calendarTarget) DayOpen()         { f.log = append(f.log, "dayopen "+f.Plan.Day.Format("01-02")) }
func (f *calendarTarget) MonthChange() {
	f.log = append(f.log, "month "+f.Plan.Month.Format("2006-01"))
}

const calendarXML = `<form name="PlanForm"><calendar name="Plan" caption="Plan audytów" enabled="{On}" onselect="PlanSelect"
  onopen="PlanOpen" onday="DayChange" ondayopen="DayOpen" onmonth="MonthChange">
  <column field="Title"/><column field="Place"/></calendar></form>`

func at(day, clock string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", day+" "+clock, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func newCalendar(t *testing.T) (*liveClient, *calendarTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(calendarXML))
	if err != nil {
		t.Fatal(err)
	}
	target := &calendarTarget{}
	target.Plan.st.now = func() time.Time { return at("2026-03-18", "14:00") }
	target.Plan.Rows = []auditRow{
		{"Audyt <1>", "Lab", at("2026-03-10", "09:30"), time.Time{}},
		{"Przegląd", "", at("2026-03-30", "00:00"), at("2026-04-02", "00:00")},
		{"Bez daty", "", time.Time{}, time.Time{}},
		{"Wstecz", "", at("2026-03-10", "00:00"), at("2026-03-01", "00:00")},
	}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, target
}

var (
	calendarDayRe   = regexp.MustCompile(`(?s)<td class="([^"]*)" data-sf-day="([^"]*)"([^>]*)>(.*?)</td>`)
	calendarEntryRe = regexp.MustCompile(`<button [^>]*data-sf-entry="(\d+)"[^>]*>([^<]*)</button>`)
)

// calendarDays oddaje dni siatki i wpisy każdego z nich.
func calendarDays(page string) (days []string, entries map[string][]string) {
	entries = map[string][]string{}
	for _, m := range calendarDayRe.FindAllStringSubmatch(page, -1) {
		days = append(days, m[2])
		for _, e := range calendarEntryRe.FindAllStringSubmatch(m[4], -1) {
			entries[m[2]] = append(entries[m[2]], e[2])
		}
	}
	return days, entries
}

// REQ: CTL-018
func TestCalendarShowsMonth(t *testing.T) {
	c, target := newCalendar(t)
	page := c.get("/")
	days, entries := calendarDays(page)
	// Marzec 2026 zaczyna się w niedzielę: sześć pełnych tygodni od poniedziałku.
	if len(days) != 42 || days[0] != "2026-02-23" || days[41] != "2026-04-05" {
		t.Fatalf("%d days, %v", len(days), days)
	}
	if got := entries["2026-03-10"]; !slices.Equal(got, []string{"09:30 Audyt &lt;1&gt; Lab", "Wstecz"}) {
		t.Errorf("10 March: %q", got)
	}
	for _, d := range []string{"2026-03-30", "2026-03-31", "2026-04-01", "2026-04-02"} {
		if !slices.Equal(entries[d], []string{"Przegląd"}) {
			t.Errorf("%s: %q", d, entries[d])
		}
	}
	if len(entries) != 5 {
		t.Errorf("entries on %d days", len(entries))
	}
	for _, want := range []string{"marzec 2026", `data-sf-day="2026-03-18" id="sf-PlanForm-Plan-day-2026-03-18" tabindex="0" aria-selected="false" aria-current="date"`, "pon."} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	target.Plan.GoTo(at("2027-02-01", "12:00")) // luty od poniedziałku do niedzieli: cztery tygodnie
	if days, _ = calendarDays(c.get("/")); len(days) != 28 || days[0] != "2027-02-01" {
		t.Errorf("February 2027: %d days from %s", len(days), days[0])
	}
	target.Plan.Select(1)
	if target.Plan.Day != at("2026-03-30", "00:00") || target.Plan.Current().Title != "Przegląd" {
		t.Errorf("Select: day %v", target.Plan.Day)
	}
	if got := target.Plan.OnDay(at("2026-03-10", "23:59")); !slices.Equal(got, []int{0, 3}) {
		t.Errorf("OnDay = %v", got)
	}
	// Zakres na tysiące lat nie może kosztować więcej niż widoczny miesiąc.
	target.Plan.Rows[1].To = at("9999-12-31", "00:00")
	if _, entries = calendarDays(c.get("/")); len(entries["2026-04-05"]) != 1 {
		t.Error("a very long entry should reach the end of the grid")
	}
}

// REQ: CTL-018
func TestCalendarEvents(t *testing.T) {
	c, target := newCalendar(t)
	for _, arg := range []string{
		"month:1", "month:-1", "month:-1", "month:0", // kwiecień, marzec, luty, dziś
		"day:2026-03-10", "day:2026-03-10", "day:2026-04-01", "dayopen:2026-04-01", "select:0", "select:0", "open:1",
		"month:5", "month:x", "day:2026-02-30", "day:", "select:9", "open:-1", "zzz:1", "",
	} {
		c.tell("Plan", arg)
	}
	want := []string{"month 2026-04", "month 2026-03", "month 2026-02", "month 2026-03", "day 03-10", "month 2026-04", "day 04-01",
		"dayopen 04-01", "select Audyt <1>", "select Przegląd", "open Przegląd"}
	if !slices.Equal(target.log, want) {
		t.Errorf("events\n%v\nwant\n%v", target.log, want)
	}
	target.Plan.Month = at("9999-12-01", "00:00")
	c.get("/")
	if c.tell("Plan", "month:1"); target.Plan.Month.Year() != 9999 {
		t.Error("the calendar left the last year")
	}
	target.log, target.swapRows = nil, true
	if c.tell("Plan", "open:0"); !slices.Equal(target.log, []string{"select Audyt <1>"}) {
		t.Errorf("rows replaced by onselect: %v", target.log)
	}
	target.off, target.log = true, nil
	c.get("/")
	if c.tell("Plan", "day:2026-03-11"); len(target.log) != 0 {
		t.Error("a disabled calendar took an event")
	}
}

// REQ: CTL-018
func TestCalendarContract(t *testing.T) {
	form, err := Parse(strings.NewReader(calendarXML))
	if err != nil {
		t.Fatal(err)
	}
	type noDate struct{ Title, Place string }
	if _, err := Bind(form, &struct{ Plan Calendar[noDate] }{}); err == nil || !strings.Contains(err.Error(), "date") {
		t.Errorf("a record without a date should fail at start: %v", err)
	}
	skeleton, err := form.Contract.Skeleton("x")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"time"`, "sform.Calendar[PlanFormPlanRow]", "`sform:\"date\"`", "PlanSelect(row int)", "DayOpen()", "MonthChange()"} {
		if !strings.Contains(skeleton, want) {
			t.Errorf("the skeleton lacks %s\n%s", want, skeleton)
		}
	}
	var preview strings.Builder
	if err := form.HTML(&preview, nil); err != nil || !strings.Contains(preview.String(), `data-sf-month="2026-01"`) {
		t.Error("a preview without a program should always show the same month")
	}
}
