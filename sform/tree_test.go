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

// shownTree returns the visible nodes of the tree in order, as level and name.
func shownTree(page, name string) string {
	var out []string
	for _, m := range treeNameRe.FindAllStringSubmatch(gridHTML(strings.ReplaceAll(page, `data-sf-tree="`, `data-sf-grid="`), name), -1) {
		out = append(out, m[1]+m[2])
	}
	return strings.Join(out, " ")
}

func newTree(t *testing.T) (*liveClient, *treeTarget) {
	t.Helper()
	form, err := Parse(strings.NewReader(`<form name="TreeForm">
  <tree name="Units" caption="Struktura" enabled="{On}" onselect="UnitSelect" onopen="UnitOpen">
    <column field="Name" caption="Nazwa"/><column field="People" caption="Osób"/></tree>
  <tree name="Plain" collapsed="true"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &treeTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	// The order of the list need not be the order of the tree: a child may stand before its parent.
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
	// The collapsed state belongs to the record, not to the row number.
	target.Units.Rows = append([]unitRow{{"Nowa", 6, 0, 0}}, target.Units.Rows...)
	if got := shownTree(c.get("/"), "Units"); got != "1Nowa 1Firma 2Jakość 2Zarząd &lt;1&gt;" {
		t.Errorf("after replacing the rows: %s", got)
	}
	target.Units.Select(1) // Lab, hidden under the collapsed Jakość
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
	// Missing parent, a parent pointing at itself, a loop and a repeated key: no record is lost or hangs.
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
		t.Error("a tree column took a grid option")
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
	if _, err := Bind(form, &struct{ T Grid[unitRow] }{}); err == nil {
		t.Error("a grid in place of a tree should fail at start")
	}
	skeleton, err := form.Contract.Skeleton("x")
	if err != nil || !strings.Contains(skeleton, "sform.Tree[FTRow]") || !strings.Contains(skeleton, "`sform:\"parent\"`") || !strings.Contains(skeleton, "TSelect(row int)") {
		t.Errorf("skeleton: %v\n%s", err, skeleton)
	}
}

// fileTreeTarget: a tree whose nodes the file lists; the program has only the field and the procedure.
type fileTreeTarget struct {
	Sections Tree[TreeNode]
	chosen   []string
}

func (f *fileTreeTarget) SectionSelect(row int) {
	f.chosen = append(f.chosen, f.Sections.Rows[row].Value)
}

const fileTreeForm = `<form name="SettingsForm">
  <tree name="Sections" caption="Ustawienia" onselect="SectionSelect">
    <node value="General" caption="Ogólne"/>
    <node value="Data" caption="Dane" collapsed="true">
      <node value="Import"/>
      <node value="Export" caption="Eksport">
        <node value="Csv" caption="CSV"/>
      </node>
    </node>
    <node value="Print" caption="Wydruk"/>
  </tree></form>`

// Nodes from the file: the file's order, collapsing at the node, the procedure with the record number, and without
// a program the same picture.
// REQ: CTL-043
func TestTreeNodesFromFile(t *testing.T) {
	form, err := Parse(strings.NewReader(fileTreeForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &fileTreeTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	if got := target.Sections.Rows; len(got) != 6 || got[2] != (TreeNode{"Import", "Data", "Import"}) || got[4] != (TreeNode{"Csv", "Export", "CSV"}) {
		t.Errorf("rows from the file: %v", got)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	if got := shownTree(c.get("/"), "Sections"); got != "1Ogólne 1Dane 1Wydruk" {
		t.Errorf("a node with collapsed=\"true\" starts folded: %s", got)
	}
	c.tell("Sections", "toggle:1")
	if got := shownTree(c.get("/"), "Sections"); got != "1Ogólne 1Dane 2Import 2Eksport 3CSV 1Wydruk" {
		t.Errorf("after unfolding: %s", got)
	}
	c.tell("Sections", "select:4")
	if !slices.Equal(target.chosen, []string{"Csv"}) || target.Sections.Current().Value != "Csv" {
		t.Errorf("chosen %v", target.chosen)
	}
	// The file without a program and the text renderer show the same nodes.
	var page strings.Builder
	if err := form.HTML(&page, nil); err != nil {
		t.Fatal(err)
	}
	if got := shownTree(page.String(), "Sections"); got != "1Ogólne 1Dane 1Wydruk" {
		t.Errorf("without a program: %s", got)
	}
	var text strings.Builder
	if err := form.Text(&text, nil, TextOptions{Width: 40}); err != nil || !strings.Contains(text.String(), "Wydruk") || strings.Contains(text.String(), "Import") {
		t.Errorf("text: %v\n%s", err, text.String())
	}
	// Skeleton: the field Tree[TreeNode] and no row struct.
	skeleton, err := form.Contract.Skeleton("x")
	if err != nil || !strings.Contains(skeleton, "Sections sform.Tree[sform.TreeNode]") || strings.Contains(skeleton, "Row struct") {
		t.Errorf("skeleton: %v\n%s", err, skeleton)
	}
}

// REQ: CTL-043
func TestTreeNodesChecked(t *testing.T) {
	for source, code := range map[string]string{
		`<column field="Name"/><node value="a"/>`:    CodeConflict,
		`<node value="a"><node value="a"/></node>`:   CodeConflict,
		`<node caption="a"/>`:                        CodeMissingAttribute,
		`<node value="a"><column field="x"/></node>`: CodeMisplacedElement,
		`<node value="a" hint="x"/>`:                 CodeUnknownAttribute,
	} {
		_, err := Parse(strings.NewReader(`<form name="F"><tree name="T">` + source + `</tree></form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: %v, want %s", source, err, code)
		}
	}
	if _, err := Parse(strings.NewReader(`<form name="F"><choice name="C"><node value="a"/></choice></form>`)); err == nil || !strings.Contains(err.Error(), CodeMisplacedElement) {
		t.Errorf("a node outside a tree: %v", err)
	}
	form, err := Parse(strings.NewReader(fileTreeForm))
	if err != nil {
		t.Fatal(err)
	}
	var wrong struct{ Sections Tree[unitRow] }
	if _, err := Bind(form, &wrong); err == nil || !strings.Contains(err.Error(), "sform.Tree[sform.TreeNode]") {
		t.Errorf("a tree of file nodes bound to another record: %v", err)
	}
}
