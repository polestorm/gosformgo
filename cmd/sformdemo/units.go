package main

import (
	_ "embed"

	"github.com/polestorm/gosformgo/sform"
)

//go:embed units.sform.xml
var unitsForm []byte

// OrgUnit is one unit of the organisation; Parent is the ID of the unit above it.
type OrgUnit struct {
	ID     int `sform:"key"`
	Parent int `sform:"parent"`
	Name   string
	Head   string
	People int
}

// UnitsForm shows a tree next to the fields of the selected record (master and detail).
type UnitsForm struct {
	Window             sform.Window
	Units              sform.Tree[OrgUnit]
	Expand, Collapse   sform.Button
	AddUnit, CloseForm sform.Button
	UnitName, UnitHead sform.Edit
	Path               sform.Note
}

func (f *UnitsForm) FormCreate() {
	f.Units.Rows = []OrgUnit{
		{1, 0, "Zarząd", "Anna Wilk", 3},
		{2, 1, "Jakość", "Piotr Lis", 9}, {3, 2, "Laboratorium", "Ewa Sowa", 6}, {4, 2, "Audyt wewnętrzny", "Jan Kos", 2},
		{5, 1, "Produkcja", "Marek Dąb", 48}, {6, 5, "Linia A", "Ola Brzoza", 22}, {7, 5, "Linia B", "Igor Buk", 21},
		{8, 5, "Utrzymanie ruchu", "Adam Klon", 5}, {9, 1, "Zakupy", "Iga Wierzba", 4},
	}
}

func (f *UnitsForm) HasUnit() bool { return f.Units.Current() != nil }

// UnitSelect shows the selected unit in the fields beside the tree.
func (f *UnitsForm) UnitSelect(row int) {
	u := f.Units.Rows[row]
	f.UnitName.Value, f.UnitHead.Value = u.Name, u.Head
	f.showPath()
}

// UnitChange writes the fields to the selected unit; the tree shows the change by itself.
func (f *UnitsForm) UnitChange() {
	if u := f.Units.Current(); u != nil {
		u.Name, u.Head = f.UnitName.Value, f.UnitHead.Value
		f.showPath()
	}
}

func (f *UnitsForm) AddUnitClick() {
	above := f.Units.Current()
	if above == nil {
		return
	}
	id := 0
	for _, u := range f.Units.Rows {
		id = max(id, u.ID)
	}
	f.Units.Rows = append(f.Units.Rows, OrgUnit{ID: id + 1, Parent: above.ID, Name: "Nowa jednostka"})
	row := len(f.Units.Rows) - 1
	f.Units.Select(row)
	f.UnitSelect(row)
}

func (f *UnitsForm) ExpandClick()   { f.Units.ExpandAll() }
func (f *UnitsForm) CollapseClick() { f.Units.CollapseAll() }

// showPath writes out the path from the top of the organisation to the selected unit.
func (f *UnitsForm) showPath() {
	u := f.Units.Current()
	path := u.Name
	for up := u.Parent; up != 0; {
		for _, other := range f.Units.Rows {
			if other.ID == up {
				path, up = other.Name+" › "+path, other.Parent
				break
			}
		}
	}
	f.Path.Text = path
}
