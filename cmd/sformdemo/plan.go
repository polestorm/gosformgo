package main

import (
	_ "embed"
	"slices"
	"time"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed plan.sform.xml
var planForm []byte

// PlanEntry is one entry of the plan: an audit, a review or a calibration.
type PlanEntry struct {
	From  time.Time `sform:"date"`
	Until time.Time `sform:"until"`
	Kind  string
	Unit  string
}

// PlanForm shows a month of entries and edits the selected one.
type PlanForm struct {
	Window      sform.Window
	Plan        sform.Calendar[PlanEntry]
	Kind        sform.Choice
	Unit        sform.Edit
	From, Until sform.Date
	Add, Remove sform.Button
	CloseForm   sform.Button
}

// FormCreate układa przykładowe wpisy wokół bieżącego miesiąca.
func (f *PlanForm) FormCreate() {
	now := time.Now()
	day := func(d, hour, minute int) time.Time {
		return time.Date(now.Year(), now.Month(), d, hour, minute, 0, 0, time.Local)
	}
	f.Plan.Rows = []PlanEntry{
		{day(4, 9, 30), time.Time{}, "Audyt", "Laboratorium"},
		{day(10, 0, 0), day(12, 0, 0), "Wzorcowanie", "Linia A"},
		{day(12, 13, 0), time.Time{}, "Audyt", "Zakupy"},
		{day(27, 10, 0), time.Time{}, "Przegląd", "Zarząd"},
	}
}

func (f *PlanForm) HasEntry() bool { return f.Plan.Current() != nil }
func (f *PlanForm) HasDay() bool   { return !f.Plan.Day.IsZero() }

// PlanSelect pokazuje wskazany wpis w polach pod planem.
func (f *PlanForm) PlanSelect(row int) {
	e := f.Plan.Rows[row]
	f.Kind.Value, f.Unit.Value, f.From.Value, f.Until.Value = e.Kind, e.Unit, e.From, e.Until
}

// DayChange: wskazanie dnia zdejmuje wybór wpisu.
func (f *PlanForm) DayChange() { f.clear() }

func (f *PlanForm) EntryChange() {
	if e := f.Plan.Current(); e != nil {
		*e = PlanEntry{f.From.Value, f.Until.Value, f.Kind.Value, f.Unit.Value}
	}
}

func (f *PlanForm) AddClick() {
	f.Plan.Rows = append(f.Plan.Rows, PlanEntry{From: f.Plan.Day, Kind: "Audyt", Unit: "nowa jednostka"})
	row := len(f.Plan.Rows) - 1
	f.Plan.Select(row)
	f.PlanSelect(row)
}

func (f *PlanForm) RemoveClick() {
	f.Plan.Rows = slices.Delete(f.Plan.Rows, f.Plan.Selected, f.Plan.Selected+1)
	f.clear()
}

func (f *PlanForm) CloseClick() { f.Window.Close() }

func (f *PlanForm) clear() {
	f.Plan.Select(-1)
	f.Unit.Value, f.From.Value, f.Until.Value = "", time.Time{}, time.Time{}
}
