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
		`<fields><edit name="A" label="A" var="deletable"/></fields>`:                              CodeUnknownAttribute, // pole nie ma deletable
		`<fields><edit name="A" label="A" var="visibel"/></fields>`:                                CodeUnknownAttribute, // literówka
		`<group var="deletable"><fields><edit name="A" label="A"/></fields></group>`:               CodeUnknownAttribute, // nic w grupie nie ma deletable
		`<fields><edit name="A" label="A" var="visible visible"/></fields>`:                        CodeConflict,
		`<fields><edit name="A" label="A" var="all visible"/></fields>`:                            CodeConflict,
		`<fields><edit name="A" label="A" var="name"/></fields>`:                                   CodeConflict,
		`<fields><choice name="A" label="A" var="multiple"><item value="a"/></choice></fields>`:    CodeConflict,
		`<fields><edit name="A" label="A" var=" "/></fields>`:                                      CodeBadValue,
		`<fields><choice name="A" label="A" multiple="{Many}"><item value="a"/></choice></fields>`: CodeBadReference, // stały zawsze
		`<buttons><button name="B" caption="B" onclick="{Handler}"/></buttons>`:                    CodeBadReference, // nazwa procedury
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + source + `</form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: want %s, got %v", source, code, err)
		}
	}
	for _, ok := range []string{
		`<form name="F" var="all"><fields><edit name="A" label="A"/></fields></form>`,
		`<form name="F" var="deletable"><table name="T" deletable="true"><column field="A" label="A"/></table></form>`, // w środku jest tabela
		`<form name="F"><table name="T" deletable="{CanDelete}" editable="{CanEdit}"><column field="A" label="A"/></table></form>`,
	} {
		if _, err := Parse(strings.NewReader(ok)); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
}

const varForm = `<form name="VarForm">
  <group name="Box" caption="Ramka" var="visible">
    <fields>
      <edit name="Title" label="Tytuł" var="label"/>
      <edit name="Fixed" label="Stałe"/>
    </fields>
  </group>
  <table name="Rows" editable="true" deletable="false" var="deletable" insertable="{CanInsert}">
    <column field="Name" label="Nazwa"/>
  </table>
  <buttons><button name="Go" caption="Dalej" onclick="GoClick"/></buttons>
</form>`

type varRow struct{ Name string }

type varTarget struct {
	Box          Panel
	Title, Fixed Edit
	Rows         Table[varRow]
	Go           Button
	insert       bool
	errs         []error
}

func (f *varTarget) CanInsert() bool { return f.insert }
func (f *varTarget) GoClick() {
	f.errs = append(f.errs[:0],
		f.Title.Set("label", "Nowy tytuł"),
		f.Rows.Set("deletable", true),
		f.Fixed.Set("label", "x"),        // spoza var
		f.Rows.Set("insertable", true),   // z klamry: tylko metoda
		f.Rows.Set("name", "Other"),      // stały zawsze
		f.Title.Set("label", 7),          // liczba zapisana jako tekst jest dobra
		f.Rows.Set("deletable", "maybe"), // zła wartość
	)
	f.Fixed.Visible = false // w grupie z var="visible"
	f.Go.Enabled = false    // spoza var: zostanie cofnięte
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
	if v, _ := a.Title.Get("label"); v != "7" {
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
	// Drugie okno tego samego formularza ma własne wartości.
	if v, _ := b.Title.Get("label"); v != "Tytuł" {
		t.Errorf("the other window changed too: %q", v)
	}
	if rtB.text(TextOptions{Width: 80}) != pageB {
		t.Error("the other window looks different")
	}
	if !strings.Contains(rtA.text(TextOptions{Width: 80}), "7") {
		t.Error("the changed label should show")
	}
	// Formularz bez var i bez nowych klamer nie kopiuje drzewa.
	plain, _ := Parse(strings.NewReader(`<form name="P"><fields><edit name="A" label="A"/></fields></form>`))
	var p struct{ A Edit }
	rt, err := Bind(plain, &p)
	if err != nil || rt.form != plain {
		t.Errorf("a form that changes nothing should share its tree: %v", err)
	}
	if err := p.A.Set("label", "x"); err == nil || !strings.Contains(err.Error(), CodeNotVariable) {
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
	if !slices.Equal(got["Title"], []string{"label", "visible"}) || !slices.Equal(got["Rows"], []string{"deletable", "insertable"}) || got["Go"] != nil {
		t.Errorf("variable attributes in the contract: %v", got)
	}
}
