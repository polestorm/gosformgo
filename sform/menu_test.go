package sform

import (
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const menuForm = `<form name="MenuForm" caption="Okno" var="enabled visible">
  <menu>
    <submenu caption="Plik">
      <menuitem name="Save" caption="Zapisz" icon="save" shortcut="Ctrl+S" onclick="SaveClick"/>
      <separator/>
      <submenu name="Export" caption="Eksport">
        <menuitem name="Csv" caption="Do CSV" onclick="CsvClick"/>
      </submenu>
    </submenu>
    <menuitem name="Help" caption="Pomoc" shortcut="F9" onclick="HelpClick"/>
  </menu>
  <edit name="Title" caption="Tytuł"/>
</form>`

type menuTarget struct {
	Save, Csv, Help MenuItem
	Export          Panel
	Title           Edit
	calls           []string
}

func (f *menuTarget) SaveClick() { f.calls = append(f.calls, "save") }
func (f *menuTarget) CsvClick()  { f.calls = append(f.calls, "csv") }
func (f *menuTarget) HelpClick() { f.calls = append(f.calls, "help") }

// A menu item works like a button: the same event, disabled or hidden it does nothing, and a disabled submenu
// disables everything under it.
// REQ: CTL-044
func TestMenuItemsRunProcedures(t *testing.T) {
	form, err := Parse(strings.NewReader(menuForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &menuTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	page := c.get("/")
	c.token = tokenRe.FindStringSubmatch(page)[1]
	for _, want := range []string{`role="menubar"`, `data-sf-button="Save"`, `data-sf-shortcut="Ctrl+S"`, `aria-keyshortcuts="Control+S"`,
		`<kbd class="sf-shortcut">Ctrl+S</kbd>`, `role="separator"`, `aria-haspopup="menu"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if strings.Index(page, `class="sf-menu"`) > strings.Index(page, `data-sf-value="Title"`) {
		t.Error("the menu should stand above the fields")
	}
	c.send("click", "Save", nil)
	c.send("click", "Csv", nil)
	c.send("click", "Help", nil)
	target.Save.Enabled = false
	target.Export.Enabled = false
	page = c.get("/")
	c.send("click", "Save", nil)
	c.send("click", "Csv", nil)
	if got := strings.Join(target.calls, " "); got != "save csv help" {
		t.Errorf("calls: %s", got)
	}
	if !strings.Contains(page, `data-sf-button="Csv" tabindex="-1" disabled`) && !strings.Contains(page, `data-sf-button="Csv"`) {
		t.Error("no Csv item")
	}
	for _, key := range []string{"Save", "Csv"} {
		if rt.snap.clickable[key] {
			t.Errorf("%s should not be clickable", key)
		}
	}
	var text strings.Builder
	if err := rt.Text(&text, TextOptions{Width: 40}); err != nil || !strings.Contains(text.String(), "Plik  Pomoc") {
		t.Errorf("text: %v\n%s", err, text.String())
	}
}

// REQ: CTL-044
func TestMenuShortcuts(t *testing.T) {
	for _, good := range []string{"Ctrl+S", "Ctrl+Shift+E", "F9", "Shift+F2", "Ctrl+F10", "Ctrl+Delete", "Ctrl+Shift+Insert", "F12x"} {
		problem := shortcutProblem(good)
		if (problem != "") != (good == "F12x") {
			t.Errorf("%s: %q", good, problem)
		}
	}
	for _, bad := range []string{"Ctrl+W", "Ctrl+T", "Ctrl+N", "Ctrl+Q", "Ctrl+Shift+N", "Alt+S", "Ctrl+Alt+S", "Cmd+S", "S", "Shift+S",
		"Delete", "Ctrl+1", "F13", "F0", "Shift+Ctrl+S", "ctrl+s", "Ctrl+s", "F5", "F11", "F12", "Ctrl+F4", "Ctrl+Shift+I", ""} {
		if shortcutProblem(bad) == "" {
			t.Errorf("%q should be refused", bad)
		}
	}
	for source, code := range map[string]string{
		`<menu><menuitem caption="A" shortcut="Ctrl+W"/></menu>`:                                                                         CodeBadValue,
		`<menu><menuitem caption="A" shortcut="Ctrl+S"/><submenu caption="B"><menuitem caption="C" shortcut="Ctrl+S"/></submenu></menu>`: CodeConflict,
		`<menu/>`: CodeMissingAttribute,
		`<edit name="A"/><menu><menuitem caption="A"/></menu>`:                     CodeMisplacedElement,
		`<menu><menuitem caption="A"/></menu><menu><menuitem caption="B"/></menu>`: CodeMisplacedElement,
		`<menu><separator/></menu>`:                                                CodeMisplacedElement,
		`<menuitem caption="A"/>`:                                                  CodeMisplacedElement,
		`<group caption="G"><menu><menuitem caption="A"/></menu></group>`:          CodeMisplacedElement,
		`<menu><submenu><menuitem caption="A"/></submenu></menu>`:                  CodeMissingAttribute,
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + source + `</form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: %v, want %s", source, err, code)
		}
	}
}

const toolbarForm = `<form name="ToolForm">
  <menu><menuitem caption="Plik" onclick="SaveClick"/></menu>
  <toolbar>
    <tool name="Save" icon="save" caption="Zapisz" onclick="SaveClick"/>
    <separator/>
    <tool name="Grid" icon="list" caption="Siatka" toggle="true" down="true" onclick="GridClick"/>
    <tool name="Off" icon="print" caption="Drukuj" enabled="false" onclick="SaveClick"/>
  </toolbar>
  <edit name="Title" caption="Tytuł"/>
</form>`

type toolTarget struct {
	Save, Grid, Off ToolButton
	Title           Edit
	calls           []string
}

func (f *toolTarget) SaveClick() { f.calls = append(f.calls, "save") }
func (f *toolTarget) GridClick() { f.calls = append(f.calls, "grid "+strconv.FormatBool(f.Grid.Down)) }

// A toolbar button works like a button; a toggled one changes Down before the procedure, and aria-pressed shows the state.
// REQ: CTL-045
func TestToolbarRunsProcedures(t *testing.T) {
	form, err := Parse(strings.NewReader(toolbarForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &toolTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	if !target.Grid.Down {
		t.Error("down=\"true\" should start the tool pressed")
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	page := c.get("/")
	c.token = tokenRe.FindStringSubmatch(page)[1]
	for _, want := range []string{`role="toolbar"`, `title="Zapisz" aria-label="Zapisz"`, `aria-pressed="true"`,
		`aria-orientation="vertical"`, `data-sf-button="Off"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if m, b, f := strings.Index(page, `class="sf-menu"`), strings.Index(page, `class="sf-toolbar"`), strings.Index(page, `data-sf-value="Title"`); !(m < b && b < f) {
		t.Error("the toolbar should stand under the menu and above the fields")
	}
	c.send("click", "Save", nil)
	c.send("click", "Grid", nil)
	c.send("click", "Grid", nil)
	c.send("click", "Off", nil)
	if got := strings.Join(target.calls, ", "); got != "save, grid false, grid true" {
		t.Errorf("calls: %s", got)
	}
	var text strings.Builder
	if err := rt.Text(&text, TextOptions{Width: 40}); err != nil || !strings.Contains(text.String(), "Zapisz") {
		t.Errorf("text: %v\n%s", err, text.String())
	}
}

// REQ: CTL-045
func TestToolbarChecked(t *testing.T) {
	for source, code := range map[string]string{
		`<toolbar/>`:                                                                                           CodeMissingAttribute,
		`<toolbar><separator/></toolbar>`:                                                                      CodeMissingAttribute,
		`<toolbar><tool caption="A"/></toolbar>`:                                                               CodeMissingAttribute,
		`<toolbar><tool icon="save"/></toolbar>`:                                                               CodeMissingAttribute,
		`<toolbar><tool icon="save" caption="A" toggle="true"/></toolbar>`:                                     CodeMissingAttribute,
		`<toolbar><tool name="A" icon="save" caption="A" down="true"/></toolbar>`:                              CodeBadValue,
		`<edit name="A"/><toolbar><tool icon="save" caption="A"/></toolbar>`:                                   CodeMisplacedElement,
		`<toolbar><tool icon="save" caption="A"/></toolbar><toolbar><tool icon="save" caption="B"/></toolbar>`: CodeMisplacedElement,
		`<tool icon="save" caption="A"/>`:                                                                      CodeMisplacedElement,
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + source + `</form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: %v, want %s", source, err, code)
		}
	}
	// Menu and toolbar together, in both orders.
	for _, source := range []string{
		`<menu><menuitem caption="A"/></menu><toolbar><tool icon="save" caption="A"/></toolbar>`,
		`<toolbar><tool icon="save" caption="A"/></toolbar><menu><menuitem caption="A"/></menu>`,
	} {
		if _, err := Parse(strings.NewReader(`<form name="F">` + source + `<edit name="T"/></form>`)); err != nil {
			t.Errorf("%s: %v", source, err)
		}
	}
}

const byNameForm = `<form name="ByNameForm" events="by-name">
  <menu><menuitem name="Open" caption="Otwórz"/></menu>
  <toolbar><tool name="Print" icon="print" caption="Drukuj"/></toolbar>
  <buttons>
    <button name="Save" caption="Zapisz"/>
    <button name="Other" caption="Inna" onclick="SaveClick"/>
    <button name="Ok" caption="OK" result="ok"/>
  </buttons>
</form>`

type byNameTarget struct {
	Open        MenuItem
	Print       ToolButton
	Save, Other Button
	Ok          Button
	calls       []string
}

func (f *byNameTarget) OpenClick()  { f.calls = append(f.calls, "open") }
func (f *byNameTarget) PrintClick() { f.calls = append(f.calls, "print") }
func (f *byNameTarget) SaveClick()  { f.calls = append(f.calls, "save") }

type partTarget struct {
	Save, Close Button
	saved       int
}

func (f *partTarget) SaveClick() { f.saved++ }

type byNameMissing struct {
	Open  MenuItem
	Print ToolButton
	Save  Button
	Other Button
	Ok    Button
}

func (f *byNameMissing) OpenClick()  {}
func (f *byNameMissing) PrintClick() {}

// events="by-name": no onclick means {Name}Click, and a missing such method is an error at start.
// REQ: FMT-005
func TestEventsByName(t *testing.T) {
	form, err := Parse(strings.NewReader(byNameForm))
	if err != nil {
		t.Fatal(err)
	}
	var handlers []string
	for _, h := range form.Contract.Handlers {
		handlers = append(handlers, h.Name)
	}
	slices.Sort(handlers)
	if got := strings.Join(handlers, " "); got != "OpenClick PrintClick SaveClick" {
		t.Errorf("handlers: %s", got)
	}
	// SaveClick also stands in the explicit onclick of the Other button, so its absence stops the start (K3).
	if _, err := Bind(form, &byNameMissing{}); err == nil || !strings.Contains(err.Error(), "SaveClick") {
		t.Errorf("a missing SaveClick named in onclick should stop the start: %v", err)
	}
	// A procedure only from the convention may not exist: the program starts, the click calls nothing, and the absence
	// is a warning.
	partial, err := Parse(strings.NewReader(`<form name="PartForm" events="by-name"><buttons>
  <button name="Save" caption="Zapisz"/><button name="Close" caption="Zamknij"/></buttons></form>`))
	if err != nil {
		t.Fatal(err)
	}
	half := &partTarget{}
	prt, err := Bind(partial, half)
	if err != nil {
		t.Fatalf("a by-name procedure the program lacks should not stop the start: %v", err)
	}
	if w := prt.Warnings(); len(w) != 1 || !strings.Contains(w[0], "CloseClick") {
		t.Errorf("warnings: %q", w)
	}
	psrv := httptest.NewServer(prt.Handler())
	t.Cleanup(psrv.Close)
	pc := &liveClient{t: t, srv: psrv}
	pc.token = tokenRe.FindStringSubmatch(pc.get("/"))[1]
	pc.send("click", "Close", nil)
	pc.send("click", "Save", nil)
	if half.saved != 1 {
		t.Errorf("SaveClick ran %d times", half.saved)
	}
	target := &byNameTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	for _, name := range []string{"Open", "Print", "Save", "Other"} {
		c.send("click", name, nil)
	}
	if got := strings.Join(target.calls, " "); got != "open print save save" {
		t.Errorf("calls: %s", got)
	}
	// Without the option an element without onclick calls nothing, and a value outside the list is an error.
	plain, err := Parse(strings.NewReader(strings.Replace(byNameForm, ` events="by-name"`, "", 1)))
	if err != nil || len(plain.Contract.Handlers) != 1 {
		t.Errorf("without the option only the written onclick counts: %v %v", err, plain.Contract.Handlers)
	}
	if _, err := Parse(strings.NewReader(strings.Replace(byNameForm, `"by-name"`, `"yes"`, 1))); err == nil || !strings.Contains(err.Error(), CodeBadValue) {
		t.Errorf("events=\"yes\": %v", err)
	}
}
