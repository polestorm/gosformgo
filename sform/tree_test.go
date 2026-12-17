package sform

import (
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type unitRow struct {
	Name   string
	ID     int `sform:"key"`
	Parent int `sform:"parent"`
	People int
}

type treeTarget struct {
	Units, Plain     Tree[unitRow]
	selected, opened []int
	off              bool
}

func (f *treeTarget) On() bool           { return !f.off }
func (f *treeTarget) UnitSelect(row int) { f.selected = append(f.selected, row) }
func (f *treeTarget) UnitOpen(row int)   { f.opened = append(f.opened, row) }

var treeNameRe = regexp.MustCompile(`aria-level="(\d)"[^>]*><td><div class="sf-tree-cell">(?:<span class="sf-indent"></span>)*<span class="sf-twist" aria-hidden="true"></span>([^<]*)</div></td>`)

// shownTree oddaje widoczne węzły drzewa w kolejności, jako poziom i nazwę.
func shownTree(page, name string) string {
	var out []string
	for _, m := range treeNameRe.FindAllStringSubmatch(tableHTML(strings.ReplaceAll(page, `data-sf-tree="`, `data-sf-table="`), name), -1) {
		out = append(out, m[1]+m[2])
	}
	return strings.Join(out, " ")
}

func newTree(t *testing.T) (*liveClient, *treeTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(`<form name="TreeForm">
  <tree name="Units" caption="Struktura" enabled="{On}" onselect="UnitSelect" onopen="UnitOpen">
    <column field="Name" label="Nazwa"/><column field="People" label="Osób"/></tree>
  <tree name="Plain" collapsed="true"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &treeTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	// Kolejność listy nie musi być kolejnością drzewa: dziecko może stać przed rodzicem.
	rows := []unitRow{{"Lab", 3, 2, 4}, {"Firma", 1, 0, 50}, {"Jakość", 2, 1, 9}, {"Audyt", 4, 2, 2}, {"Zarząd <1>", 5, 1, 3}}
	target.Units.Rows, target.Plain.Rows = slices.Clone(rows), slices.Clone(rows)
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c, target
}

// REQ: CTL-017
func TestTreeShowsAndFolds(t *testing.T) {
	c, target := newTree(t)
	page := c.get("/")
	if got := shownTree(page, "Units"); got != "1Firma 2Jakość 3Lab 3Audyt 2Zarząd &lt;1&gt;" {
		t.Errorf("tree: %s", got)
	}
	if got := shownTree(page, "Plain"); got != "1Firma" {
		t.Errorf("a collapsed tree shows the roots: %s", got)
	}
	if !strings.Contains(page, `<td class="sf-num"><div class="sf-tree-cell">50</div></td>`) || !strings.Contains(page, `<th scope="col" class="sf-num">Osób</th>`) {
		t.Error("columns lack their values")
	}
	c.tell("Units", "toggle:2")
	if got := shownTree(c.get("/"), "Units"); got != "1Firma 2Jakość 2Zarząd &lt;1&gt;" {
		t.Errorf("after folding: %s", got)
	}
	// Stan zwinięcia należy do zapisu, nie do numeru wiersza.
	target.Units.Rows = append([]unitRow{{"Nowa", 6, 0, 0}}, target.Units.Rows...)
	if got := shownTree(c.get("/"), "Units"); got != "1Nowa 1Firma 2Jakość 2Zarząd &lt;1&gt;" {
		t.Errorf("after replacing the rows: %s", got)
	}
	target.Units.Select(1) // Lab, schowany pod zwiniętą Jakością
	if got := shownTree(c.get("/"), "Units"); !strings.Contains(got, "3Lab") || target.Units.Current().Name != "Lab" {
		t.Errorf("Select should open the way to the record: %s", got)
	}
	target.Units.CollapseAll()
	target.Units.Expand(2)
	if got := shownTree(c.get("/"), "Units"); got != "1Nowa 1Firma 2Jakość 2Zarząd &lt;1&gt;" {
		t.Errorf("CollapseAll and Expand: %s", got)
	}
	target.Units.ExpandAll()
	target.Units.Collapse(2)
	if got := shownTree(c.get("/"), "Units"); got != "1Nowa 1Firma" {
		t.Errorf("ExpandAll and Collapse: %s", got)
	}
	if got := target.Units.Children(2); !slices.Equal(got, []int{3, 5}) {
		t.Errorf("Children = %v", got)
	}
}

// REQ: CTL-017
func TestTreeEvents(t *testing.T) {
	c, target := newTree(t)
	c.tell("Units", "select:2")
	c.tell("Units", "select:2")
	c.tell("Units", "open:0")
	for _, bad := range []string{"select:9", "select:-1", "open:x", "toggle:", "toggle:0", "zzz:1"} {
		c.tell("Units", bad)
	}
	if !slices.Equal(target.selected, []int{2, 0}) || !slices.Equal(target.opened, []int{0}) || target.Units.Selected != 0 {
		t.Errorf("selected %v, opened %v, now %d", target.selected, target.opened, target.Units.Selected)
	}
	target.off = true
	c.get("/")
	c.tell("Units", "select:1")
	if target.Units.Selected != 0 {
		t.Error("a disabled tree took an event")
	}
}

// REQ: CTL-017
func TestTreeBrokenData(t *testing.T) {
	c, target := newTree(t)
	// Brak rodzica, rodzic wskazujący na siebie, pętla i powtórzony klucz: żaden zapis nie ginie ani nie zawiesza.
	target.Units.Rows = []unitRow{{"Sierota", 1, 99, 0}, {"Sam", 2, 2, 0}, {"A", 3, 4, 0}, {"B", 4, 3, 0}, {"Pod B", 5, 4, 0}, {"Drugi", 1, 0, 0}, {"Dziecko", 7, 1, 0}}
	if got := shownTree(c.get("/"), "Units"); got != "1Sierota 2Dziecko 1Sam 1A 2B 3Pod B 1Drugi" {
		t.Errorf("tree: %s", got)
	}
	deep := make([]unitRow, 20000)
	for i := range deep {
		deep[i] = unitRow{"x", i + 1, i, 0}
	}
	target.Units.Rows = deep
	if n := strings.Count(c.get("/"), "<tr data-sf-item"); n < len(deep) {
		t.Errorf("a deep tree drew %d rows", n)
	}
}

// REQ: CTL-017
func TestTreeContract(t *testing.T) {
	if _, err := Parse(strings.NewReader(`<form name="F"><tree name="T"><column field="A" sortable="true"/></tree></form>`)); err == nil {
		t.Error("a tree column took a table option")
	}
	form, err := Parse(strings.NewReader(`<form name="F"><tree name="T" onselect="TSelect"><column field="Name"/></tree></form>`))
	if err != nil {
		t.Fatal(err)
	}
	type noParent struct {
		Name string
		ID   int `sform:"key"`
	}
	if _, err := Bind(form, &struct{ T Tree[noParent] }{}); err == nil || !strings.Contains(err.Error(), "parent") {
		t.Errorf("a record without a parent field should fail at start: %v", err)
	}
	if _, err := Bind(form, &struct{ T Table[unitRow] }{}); err == nil {
		t.Error("a table in place of a tree should fail at start")
	}
	skeleton, err := form.Contract.Skeleton("x")
	if err != nil || !strings.Contains(skeleton, "sform.Tree[FTRow]") || !strings.Contains(skeleton, "`sform:\"parent\"`") || !strings.Contains(skeleton, "TSelect(row int)") {
		t.Errorf("skeleton: %v\n%s", err, skeleton)
	}
}
