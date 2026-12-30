package sform

import (
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const actionForm = `<form name="ActionForm" events="by-name">
  <menu>
    <submenu caption="Rekord">
      <menuitem name="NewItem" caption="Nowy" type="new"/>
    </submenu>
  </menu>
  <toolbar>
    <tool name="NextTool" icon="right" caption="Następny" type="next"/>
  </toolbar>
    <edit name="Title" caption="Tytuł" required="true"/>
  <buttons>
    <button name="Cancel" caption="Anuluj" type="cancel"/>
    <button name="Save" caption="Zapisz" type="save"/>
  </buttons>
</form>`

type actionTarget struct {
	NewItem  MenuItem
	NextTool ToolButton
	Title    Edit
	Cancel   Button
	Save     Button
	done     []Action
}

func (f *actionTarget) Action(a Action) {
	f.done = append(f.done, a)
	if a == ActionSave && f.Title.Value == "zły" {
		f.Title.Error = "Taki tytuł już jest"
	}
}

// REQ: CTL-050
func TestActionRunsTheStandardAction(t *testing.T) {
	form, err := Parse(strings.NewReader(actionForm))
	if err != nil {
		t.Fatal(err)
	}
	if hs := form.Contract.Handlers; len(hs) != 1 || hs[0].Name != "Action" || !hs[0].Action {
		t.Fatalf("the contract should ask for one Action method, not by-name procedures: %+v", hs)
	}
	target := &actionTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := (&web{t: t, srv: srv}).client("/", (&liveClient{t: t, srv: srv}).get("/"))
	c.path = ""

	// save with an empty required field: the action does not start, the field shows an error.
	c.send("click", "Save", map[string]any{"Title": ""})
	if len(target.done) != 0 || target.Title.Error == "" {
		t.Fatalf("save on an invalid form should not reach the program: %v, error %q", target.done, target.Title.Error)
	}
	// cancel does not check the fields.
	c.send("click", "Cancel", map[string]any{"Title": ""})
	// A menu item and a toolbar button lead to the same method.
	c.send("click", "NewItem", map[string]any{"Title": ""})
	c.send("click", "NextTool", map[string]any{"Title": ""})
	c.send("click", "Save", map[string]any{"Title": "Raport"})
	if want := []Action{ActionCancel, ActionNew, ActionNext, ActionSave}; !slices.Equal(target.done, want) {
		t.Errorf("actions: got %v, want %v", target.done, want)
	}
	// An action reports a field error like any procedure.
	c.send("click", "Save", map[string]any{"Title": "zły"})
	if page := c.get("/"); !strings.Contains(page, "Taki tytuł już jest") {
		t.Error("an error the action set should be shown at the field")
	}

	// The program skeleton has the Action method.
	if sk, err := form.Contract.Skeleton("main"); err != nil || !strings.Contains(sk, "func (f *ActionForm) Action(a sform.Action) {}") {
		t.Errorf("the skeleton should have the Action method: %v\n%s", err, sk)
	}
}

// REQ: CTL-050
func TestActionChecked(t *testing.T) {
	for source, code := range map[string]string{
		`<buttons><button name="B" caption="B" type="save" onclick="BClick"/></buttons>`: CodeConflict,
		`<buttons><button name="B" caption="B" type="print"/></buttons>`:                 CodeBadValue,
		`<edit name="E" caption="E" type="save"/>`:                                       CodeUnknownAttribute,
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + source + `</form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: want %s, got %v", source, code, err)
		}
	}
	form, err := Parse(strings.NewReader(`<form name="F"><buttons><button name="B" caption="B" type="save"/></buttons></form>`))
	if err != nil {
		t.Fatal(err)
	}
	var target struct{ B Button }
	if _, err := Bind(form, &target); err == nil || !strings.Contains(err.Error(), "Action(a sform.Action)") {
		t.Errorf("a program without Action should be refused at start (K3): %v", err)
	}
}
