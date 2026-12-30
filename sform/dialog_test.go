package sform

import (
	"net/http"
	"strings"
	"testing"
)

const dialogOwnerForm = `<form name="OwnerForm">
  <edit name="Title"/>
  <buttons><button name="Sign" caption="Podpisz" onclick="SignClick"/><button name="Wrong" caption="Źle" onclick="WrongClick"/></buttons>
</form>`

const reasonForm = `<form name="ReasonForm" caption="{Title}">
  <note name="Subject"/>
  <edit name="Reason" required="true"/>
  <edit name="Place" value="Biuro"/>
  <edit name="Password" secret="true" required="true" visible="{Signed}"/>
  <number name="Count"/>
  <grid name="Items"><column field="Name"/></grid>
  <buttons>
    <button name="OK" caption="Dalej" default="true" result="ok" onclick="OKClick"/>
    <button name="Later" caption="Odłóż" result="{LaterResult}"/>
    <button name="Back" caption="Wróć" cancel="true" result="back"/>
  </buttons>
</form>`

type reasonTarget struct {
	Subject                 Note
	Reason, Place, Password Edit
	Count                   Number
	Items                   Grid[struct{ Name string }]
	OK, Later, Back         Button

	signed bool
	check  func(password string) string
}

func (d *reasonTarget) Title() string       { return "Powód" }
func (d *reasonTarget) LaterResult() string { return "later" }
func (d *reasonTarget) Signed() bool        { return d.signed }
func (d *reasonTarget) OKClick()            { d.Password.Error = d.check(d.Password.Value) }

type dialogOwner struct {
	Window      Window
	Title       Edit
	Sign, Wrong Button

	dialog *reasonTarget
	result string
}

func (f *dialogOwner) SignClick() {
	d := &reasonTarget{signed: true, check: func(p string) string {
		if p != "right" {
			return "Złe hasło"
		}
		return ""
	}}
	d.Subject.Text, d.Reason.Value = "Zamknięcie", "wstępny"
	d.Count.Value, d.Items.Rows = NewDecimal(3, 0), []struct{ Name string }{{"wiersz"}}
	f.dialog = d
	f.result = f.Window.ShowModal("ReasonForm", d)
	f.Title.Value = d.Reason.Value + "/" + d.Place.Value
}

func (f *dialogOwner) WrongClick() { f.Window.ShowModal("ReasonForm", "not a struct") }

func newDialog(t *testing.T) (*web, *dialogOwner) {
	t.Helper()
	wb := newInstances(t, false)
	f := &dialogOwner{}
	owner, err := Parse(strings.NewReader(dialogOwnerForm))
	if err != nil {
		t.Fatal(err)
	}
	reason, err := Parse(strings.NewReader(reasonForm))
	if err != nil {
		t.Fatal(err)
	}
	if err := RegisterSingle(wb.app, owner, func(*Create) (*dialogOwner, error) { return f, nil }); err != nil {
		t.Fatal(err)
	}
	if err := RegisterDialog[reasonTarget](wb.app, reason); err != nil {
		t.Fatal(err)
	}
	return wb, f
}

// A window that a procedure fills in and reads: initial values, a check in the program, the button's result.
// REQ: APP-009
func TestDialogIsFilledCheckedAndRead(t *testing.T) {
	wb, f := newDialog(t)
	c, path, _ := wb.open("/OwnerForm/")
	at := resolve(path, c.send("click", "Sign", nil).Go)
	d, _, page := wb.open(at)
	for _, want := range []string{"Zamknięcie", `value="wstępny"`, `value="Biuro"`, `value="3"`, "wiersz", "<h1 class=\"sf-title\">Powód</h1>"} {
		if !strings.Contains(page, want) {
			t.Errorf("the window lacks %q:\n%s", want, page)
		}
	}
	// A missing required password: the default button does not work, and the procedure does not start.
	if got := d.send("click", "OK", map[string]any{"Reason": "bo tak", "Password": ""}); got.Go != "" || got.Focus != "Password" {
		t.Fatalf("a missing password should keep the window: %+v", got)
	}
	// An error from the program leaves the window open with the cursor in the wrong field.
	if got := d.send("click", "OK", map[string]any{"Password": "wrong"}); got.Go != "" || got.Focus != "Password" || f.dialog.Password.Error != "Złe hasło" {
		t.Fatalf("a refused password should keep the window: %+v, %q", got, f.dialog.Password.Error)
	}
	if got := d.send("click", "OK", map[string]any{"Password": "right"}); resolve(at, got.Go) != path {
		t.Fatalf("the window should close: %+v", got)
	}
	c, _, _ = wb.open(path)
	c.send("sync", "", nil)
	if f.result != "ok" || f.Title.Value != "bo tak/Biuro" {
		t.Errorf("result %q, %q", f.result, f.Title.Value)
	}
}

// Only the default button checks the fields; every other one closes the window despite gaps. A message from the
// program, also in a cell, stops all of them except cancelling.
// REQ: APP-009
func TestDialogButtonsWithoutProcedures(t *testing.T) {
	for _, tc := range []struct{ button, count, want string }{
		{"Back", "abc", "back"}, {"Later", "abc", "later"},
	} {
		wb, f := newDialog(t)
		c, path, _ := wb.open("/OwnerForm/")
		d, _, _ := wb.open(resolve(path, c.send("click", "Sign", nil).Go))
		got := d.send("click", tc.button, map[string]any{"Reason": "", "Count": tc.count})
		if got.Go == "" {
			t.Fatalf("%s with %q: %+v", tc.button, tc.count, got)
		}
		c, _, page := wb.open(path)
		focus := c.send("sync", "", nil).Focus
		if f.result != tc.want {
			t.Errorf("%s returned %q", tc.button, f.result)
		}
		if focus != "Sign" && !strings.Contains(page, `data-sf-focus="Sign"`) {
			t.Errorf("the cursor should return to the button that opened the window, not %q", focus)
		}
	}
	wb, f := newDialog(t)
	c, path, _ := wb.open("/OwnerForm/")
	d, _, _ := wb.open(resolve(path, c.send("click", "Sign", nil).Go))
	f.dialog.Items.SetError(0, "Name", "Nie ten")
	if got := d.send("click", "Later", nil); got.Go != "" {
		t.Errorf("a message of the program in a cell should keep the window: %+v", got)
	}
	if got := d.send("click", "Back", nil); got.Go == "" {
		t.Error("cancel should always close the window")
	}
}

// REQ: APP-009
func TestDialogIsOnlyForProcedures(t *testing.T) {
	wb, _ := newDialog(t)
	if status, loc, _ := wb.do("GET", "/ReasonForm/"); status != http.StatusSeeOther || loc != "../" {
		t.Errorf("the window should not open by its address: %d %q", status, loc)
	}
	c, _, _ := wb.open("/OwnerForm/")
	if got := c.send("click", "Wrong", nil); !strings.Contains(got.Error, "ShowModal") || !strings.Contains(got.Error, "reasonTarget") {
		t.Errorf("a wrong argument should say what to pass: %q", got.Error)
	}
	form, _ := Parse(strings.NewReader(`<form name="Again" startover="true"><note name="N"/></form>`))
	if err := RegisterDialog[struct{ N Note }](wb.app, form); err == nil {
		t.Error("a window whose values belong to its caller cannot start over")
	}
}

// A button's result also closes an ordinary form, and in a preview it only reports.
// REQ: APP-009
func TestButtonResultOutsideDialogs(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><edit name="A"/><buttons><button name="B" caption="Zamknij" cancel="true" result="closed"/></buttons></form>`))
	if err != nil {
		t.Fatal(err)
	}
	type target struct {
		A Edit
		B Button
	}
	wb := newInstances(t, false)
	if err := Register(wb.app, form, func(*Create) (*target, error) { return &target{}, nil }); err != nil {
		t.Fatal(err)
	}
	c, path, _ := wb.open("/F/")
	if got := c.send("click", "B", nil); resolve(path, got.Go) != "/" {
		t.Errorf("the button should close the form: %+v", got)
	}
	called := ""
	rt, err := Preview{Called: func(event, name string, _ int) { called = event + ":" + name }}.Run(form)
	if err != nil {
		t.Fatal(err)
	}
	rt.snap = rt.render()
	rt.run(&eventRequest{Version: rt.version, Event: struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
		Arg  string `json:"arg"`
	}{Kind: "click", Name: "B"}})
	if called != "result:closed" {
		t.Errorf("the preview reported %q", called)
	}
}
