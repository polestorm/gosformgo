package sform

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// REQ: FMT-007
func TestVarChecked(t *testing.T) {
	for source, code := range map[string]string{
		`<edit name="A" caption="A" var="deletable"/>`:                              CodeUnknownAttribute, // the field has no deletable
		`<edit name="A" caption="A" var="visibel"/>`:                                CodeUnknownAttribute, // typo
		`<group var="deletable"><edit name="A" caption="A"/></group>`:               CodeUnknownAttribute, // nothing in the group has deletable
		`<edit name="A" caption="A" var="visible visible"/>`:                        CodeConflict,
		`<edit name="A" caption="A" var="all visible"/>`:                            CodeConflict,
		`<edit name="A" caption="A" var="name"/>`:                                   CodeConflict,
		`<choice name="A" caption="A" var="multiple"><item value="a"/></choice>`:    CodeConflict,
		`<edit name="A" caption="A" var=" "/>`:                                      CodeBadValue,
		`<choice name="A" caption="A" multiple="{Many}"><item value="a"/></choice>`: CodeBadReference, // always fixed
		`<buttons><button name="B" caption="B" onclick="{Handler}"/></buttons>`:     CodeBadReference, // name of a procedure
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + source + `</form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: want %s, got %v", source, code, err)
		}
	}
	for _, ok := range []string{
		`<form name="F" var="all"><edit name="A" caption="A"/></form>`,
		`<form name="F" var="deletable"><grid name="T" deletable="true"><column field="A" caption="A"/></grid></form>`, // there is a grid inside
		`<form name="F"><grid name="T" deletable="{CanDelete}" editable="{CanEdit}"><column field="A" caption="A"/></grid></form>`,
	} {
		if _, err := Parse(strings.NewReader(ok)); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
}

const varForm = `<form name="VarForm">
  <group name="Box" caption="Ramka" var="visible">
      <edit name="Title" caption="Tytuł" var="caption"/>
      <edit name="Fixed" caption="Stałe"/>
  </group>
  <grid name="Rows" editable="true" deletable="false" var="deletable" insertable="{CanInsert}">
    <column field="Name" caption="Nazwa"/>
  </grid>
  <buttons><button name="Go" caption="Dalej" onclick="GoClick"/></buttons>
</form>`

type varRow struct{ Name string }

type varTarget struct {
	Box          Panel
	Title, Fixed Edit
	Rows         Grid[varRow]
	Go           Button
	insert       bool
	errs         []error
}

func (f *varTarget) CanInsert() bool { return f.insert }
func (f *varTarget) GoClick() {
	f.errs = append(f.errs[:0],
		f.Title.Set("caption", "Nowy tytuł"),
		f.Rows.Set("deletable", true),
		f.Fixed.Set("caption", "x"),      // outside var
		f.Rows.Set("insertable", true),   // from braces: only the method
		f.Rows.Set("name", "Other"),      // always fixed
		f.Title.Set("caption", 7),        // a number written as text is fine
		f.Rows.Set("deletable", "maybe"), // wrong value
	)
	f.Fixed.Visible = false // in a group with var="visible"
	f.Go.Enabled = false    // outside var: will be reverted
}

// REQ: FMT-007
func TestVarLetsTheProgramChangeOnlyWhatTheFormNames(t *testing.T) {
	form, err := Parse(strings.NewReader(varForm))
	if err != nil {
		t.Fatal(err)
	}
	a, b := &varTarget{}, &varTarget{}
	rtA, err := Bind(form, a)
	if err != nil {
		t.Fatal(err)
	}
	rtB, err := Bind(form, b)
	if err != nil {
		t.Fatal(err)
	}
	pageB := rtB.text(TextOptions{Width: 80})

	a.insert = true
	rtA.render()
	a.GoClick()
	codes := []string{"", "", CodeNotVariable, CodeNotVariable, CodeNotVariable, "", CodeBadValue}
	for i, err := range a.errs {
		var e *Error
		if got := ""; err != nil {
			if !errors.As(err, &e) {
				t.Fatalf("%d: %v is not an *Error", i, err)
			}
			got = e.Code
			if got != codes[i] {
				t.Errorf("%d: got %s (%v), want %q", i, got, err, codes[i])
			}
		} else if codes[i] != "" {
			t.Errorf("%d: want %s, got nil", i, codes[i])
		}
	}
	rtA.render()
	if v, _ := a.Title.Get("caption"); v != "7" {
		t.Errorf("label = %q", v)
	}
	if v, _ := a.Rows.Get("deletable"); v != "true" {
		t.Errorf("deletable = %q", v)
	}
	if v, _ := a.Rows.Get("insertable"); v != "true" {
		t.Errorf("insertable from {CanInsert} = %q", v)
	}
	if v, ok := a.Rows.Get("sortable"); !ok || v != "false" {
		t.Errorf("a bool not in the file has its default: %q %v", v, ok)
	}
	if a.Fixed.Visible || !a.Go.Enabled {
		t.Errorf("visible is variable in the group, enabled of the button is not: %v %v", a.Fixed.Visible, a.Go.Enabled)
	}
	if w := rtA.Warnings(); len(w) != 1 || !strings.Contains(w[0], CodeNotVariable) || !strings.Contains(w[0], "enabled of Go") {
		t.Errorf("warnings: %v", w)
	}
	// A second window of the same form has its own values.
	if v, _ := b.Title.Get("caption"); v != "Tytuł" {
		t.Errorf("the other window changed too: %q", v)
	}
	if rtB.text(TextOptions{Width: 80}) != pageB {
		t.Error("the other window looks different")
	}
	if !strings.Contains(rtA.text(TextOptions{Width: 80}), "7") {
		t.Error("the changed label should show")
	}
	// A form without var and without new braces does not copy the tree.
	plain, _ := Parse(strings.NewReader(`<form name="P"><edit name="A" caption="A"/></form>`))
	var p struct{ A Edit }
	rt, err := Bind(plain, &p)
	if err != nil || rt.form != plain {
		t.Errorf("a form that changes nothing should share its tree: %v", err)
	}
	if err := p.A.Set("caption", "x"); err == nil || !strings.Contains(err.Error(), CodeNotVariable) {
		t.Errorf("Set without var: %v", err)
	}
}

// REQ: API-007
func TestVarInVocabularyAndContract(t *testing.T) {
	var button ElementInfo
	for _, e := range Vocabulary() {
		if e.Name == "button" {
			button = e
		}
	}
	byName := map[string]AttributeInfo{}
	for _, a := range button.Attributes {
		byName[a.Name] = a
	}
	if !byName["name"].Fixed || !byName["type"].Fixed || byName["caption"].Fixed || byName["enabled"].Default != "true" {
		t.Errorf("fixed and default: %+v", byName)
	}
	if v := byName["var"]; v.Type != "names" || !slices.Contains(v.Values, "all") || !slices.Contains(v.Values, "caption") || slices.Contains(v.Values, "name") {
		t.Errorf("var lists the variable attributes: %+v", v)
	}
	if !byName["icon"].Program || byName["onclick"].Program {
		t.Error("braces fit a value, not a procedure")
	}
	form, err := Parse(strings.NewReader(varForm))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, v := range form.Contract.Variables {
		got[v.Name] = v.Attributes
	}
	if !slices.Equal(got["Title"], []string{"caption", "visible"}) || !slices.Equal(got["Rows"], []string{"deletable", "insertable"}) || got["Go"] != nil {
		t.Errorf("variable attributes in the contract: %v", got)
	}
}

// An attribute whose copy a field of the program holds, changed by Set, changes that field, and Get returns the
// field.
// REQ: CTL-047
func TestSetFollowsProgramCopy(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><toolbar><tool name="Bold" caption="Pogrubienie" icon="edit" toggle="true" var="down"/></toolbar>
  <status><cell name="Info" text="Gotowe" var="text"/></status></form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &struct {
		Bold ToolButton
		Info StatusCell
	}{}
	if _, err := Bind(form, target); err != nil {
		t.Fatal(err)
	}
	if err := target.Bold.Set("down", true); err != nil || !target.Bold.Down {
		t.Errorf("Set down should press the tool: %v %v", err, target.Bold.Down)
	}
	target.Info.Text = "Zapisano" // a Go program changes the field directly
	if v, _ := target.Info.Get("text"); v != "Zapisano" {
		t.Errorf("Get should give the field the bar draws, got %q", v)
	}
	if err := target.Info.Set("text", "Błąd zapisu"); err != nil || target.Info.Text != "Błąd zapisu" {
		t.Errorf("Set text should change the field: %v %q", err, target.Info.Text)
	}
}

// REQ: FMT-007
// The program and the file check the attribute's value with the same rules and the same message; the only
// difference is the empty text of a number and a date, which clears the attribute with Set.
func TestSetChecksLikeTheFile(t *testing.T) {
	for _, c := range []struct {
		as  attrSpec
		raw string
	}{
		{attrSpec{kind: kindBool}, "yes"},
		{attrSpec{kind: kindInt}, "-1"},
		{attrSpec{kind: kindNumber}, "x"},
		{attrSpec{kind: kindDate}, "31.01.2026"},
		{attrSpec{kind: kindEnum, enum: []string{"a", "b"}}, "c"},
		{attrSpec{kind: kindName}, "issueDate"},
	} {
		want := checkRaw(c.as, c.raw)
		err := checkValue(c.as, c.raw)
		if want == "" || err == nil || !strings.HasSuffix(err.Error(), "expected "+want) {
			t.Errorf("%v %q: file %q, program %v", c.as.kind, c.raw, want, err)
		}
	}
	for _, k := range []kind{kindNumber, kindDate} {
		if checkRaw(attrSpec{kind: k}, "") == "" || checkValue(attrSpec{kind: k}, "") != nil {
			t.Errorf("%v: an empty value is refused in the file and clears the attribute in Set", k)
		}
	}
}
