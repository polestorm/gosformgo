package sform

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files")

func parseFile(t *testing.T, path string) (*Form, error) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	return Parse(f)
}

func customerValues() *Values {
	return &Values{
		Bools: map[string]bool{"IsCompany": true, "IsPerson": false},
		Texts: map[string]string{"Today": "2026-12-14"},
		Sources: map[string][]Item{"Countries": {
			{Value: "PL", Caption: "Polska"}, {Value: "DE", Caption: "Niemcy"}, {Value: "FR", Caption: "Francja"},
		}},
	}
}

// REQ: FMT-001
func TestCustomerContract(t *testing.T) {
	form, err := parseFile(t, "testdata/customer.sform.xml")
	if err != nil {
		t.Fatal(err)
	}
	c := form.Contract
	if c.FormName != "CustomerForm" {
		t.Errorf("form name = %q", c.FormName)
	}
	var fields, handlers, values []string
	for _, f := range c.Fields {
		fields = append(fields, f.Name+":"+f.Element)
	}
	for _, h := range c.Handlers {
		handlers = append(handlers, h.Name+":"+h.Event)
	}
	for _, v := range c.Values {
		values = append(values, v.Name+":"+v.Type)
	}
	check := func(what string, got []string, want string) {
		if g := strings.Join(got, " "); g != want {
			t.Errorf("%s:\n got  %s\n want %s", what, g, want)
		}
	}
	check("fields", fields, "Name:edit Kind:choice NIP:edit PESEL:edit Country:choice Since:date Active:check "+
		"Street:edit PostalCode:edit City:edit Email:edit Phone:edit Notes:edit Save:button Cancel:button")
	check("handlers", handlers, "FormShow:onshow KindChange:onchange NIPChange:onchange SaveClick:onclick CancelClick:onclick")
	check("values", values, "IsCompany:bool IsPerson:bool Today:date")
	check("sources", c.Sources, "Countries")
}

// REQ: HTML-001
func TestCustomerHTML(t *testing.T) {
	form, err := parseFile(t, "testdata/customer.sform.xml")
	if err != nil {
		t.Fatal(err)
	}
	var got bytes.Buffer
	if err := form.HTML(&got, customerValues()); err != nil {
		t.Fatal(err)
	}
	const golden = "testdata/customer.golden.html"
	if *update {
		if err := os.WriteFile(golden, got.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Bytes(), want) {
		t.Errorf("HTML differs from %s; run go test -update and review the diff", golden)
	}
}

// Preview without a program: names in braces have no value, so everything is visible and lists are empty.
// REQ: HTML-002
func TestPreviewWithoutValues(t *testing.T) {
	form, err := parseFile(t, "testdata/customer.sform.xml")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := form.HTML(&b, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), " hidden") {
		t.Error("preview hides something although no value was supplied")
	}
}

// REQ: HTML-003
func TestSuppliedValuesHideControls(t *testing.T) {
	form, err := parseFile(t, "testdata/customer.sform.xml")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := form.HTML(&b, customerValues()); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, `<div data-sf-node="PESEL" hidden class="sf-field">`) {
		t.Error("PESEL should be hidden when IsPerson is false")
	}
	if !strings.Contains(out, `<option value="PL" selected>Polska</option>`) {
		t.Error("Country should list the supplied items with PL selected")
	}
	if !strings.Contains(out, `max="2026-12-14"`) {
		t.Error("Since should take max from the supplied Today")
	}
}

// REQ: FMT-001
func TestInvoiceContract(t *testing.T) {
	form, err := parseFile(t, "testdata/invoice.sform.xml")
	if err != nil {
		t.Fatal(err)
	}
	c := form.Contract
	if len(c.Grids) != 1 || c.Grids[0].Name != "Lines" {
		t.Fatalf("grids = %+v", c.Grids)
	}
	var cols []string
	for _, f := range c.Grids[0].Columns {
		cols = append(cols, f.Name+":"+f.Element)
	}
	if got, want := strings.Join(cols, " "), "Name:column Quantity:number Unit:choice NetPrice:number VatRate:choice NetValue:number"; got != want {
		t.Errorf("row fields:\n got  %s\n want %s", got, want)
	}
	// Names from columns belong to the row, not to the form.
	for _, f := range c.Fields {
		if f.Name == "Quantity" {
			t.Error("a row field leaked into the form's fields")
		}
	}
	found := false
	for _, h := range c.Handlers {
		if h.Name == "LineChange" {
			found = h.Row
		}
	}
	if !found {
		t.Error("LineChange should be a procedure that receives the row")
	}
}

// REQ: HTML-001
func TestInvoiceHTML(t *testing.T) {
	form, err := parseFile(t, "testdata/invoice.sform.xml")
	if err != nil {
		t.Fatal(err)
	}
	var got bytes.Buffer
	if err := form.HTML(&got, nil); err != nil {
		t.Fatal(err)
	}
	const golden = "testdata/invoice.golden.html"
	if *update {
		if err := os.WriteFile(golden, got.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Bytes(), want) {
		t.Errorf("HTML differs from %s; run go test -update and review the diff", golden)
	}
}

// An error about superfluous text points at the text itself (line and column), not at the element that holds it;
// an XML syntax error has a column too. The column counts characters, not bytes.
// REQ: FMT-002
func TestErrorPosition(t *testing.T) {
	src := "<form name=\"F\">\n  <lookup name=\"A\" caption=\"K\">\n    <column field=\"Name\" caption=\"N\"/>\n" +
		"    <column field=\"City\" caption=\"Ł\"/> werwwre\n  </lookup>\n  <edit name=\"B\"/>\n\n   abc <!-- x -->\n</form>"
	_, err := Parse(strings.NewReader(src))
	var errs Errors
	if !errors.As(err, &errs) {
		t.Fatalf("expected Errors, got %v", err)
	}
	var got []string
	for _, e := range errs {
		got = append(got, fmt.Sprintf("%d:%d %s", e.Line, e.Column, e.Code))
	}
	want := []string{"4:40 " + CodeUnexpectedText, "8:4 " + CodeUnexpectedText}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v\n%v", got, want, err)
	}
	if s := errs[0].Error(); !strings.HasPrefix(s, "line 4, column 40: <lookup> cannot contain text") {
		t.Errorf("message %q", s)
	}

	_, err = Parse(strings.NewReader("<form name=\"F\">\n  <edit name=\"A\"></form>"))
	if !errors.As(err, &errs) || errs[0].Code != CodeXML || errs[0].Line != 2 || errs[0].Column == 0 {
		t.Errorf("XML error without a position: %v", err)
	}
}

// REQ: FMT-002
func TestErrors(t *testing.T) {
	wrap := func(body string) string { return `<form name="F">` + body + `</form>` }
	cases := []struct {
		name, src, code string
	}{
		{"not xml", `<form name="F">`, CodeXML},
		{"wrong root", `<edit name="A"/>`, CodeMisplacedElement},
		{"unknown element", wrap(`<blink/>`), CodeUnknownElement},
		{"html element", wrap(`<div/>`), CodeUnknownElement},
		{"misplaced element", wrap(`<item value="a"/>`), CodeMisplacedElement},
		{"unknown attribute", wrap(`<edit name="A" style="color:red"/>`), CodeUnknownAttribute},
		{"class attribute", wrap(`<edit name="A" class="big"/>`), CodeUnknownAttribute},
		{"missing form name", `<form/>`, CodeMissingAttribute},
		{"missing control name", wrap(`<edit caption="A"/>`), CodeMissingAttribute},
		{"bad bool", wrap(`<edit name="A" required="yes"/>`), CodeBadValue},
		{"attribute without meaning", wrap(`<edit name="A" lines="0"/>`), CodeBadValue},
		{"bad enum", wrap(`<edit name="A" width="200px"/>`), CodeBadValue},
		{"bad format", wrap(`<edit name="A" format="swift"/>`), CodeBadValue},
		{"bad date", wrap(`<date name="A" min="14.12.2026"/>`), CodeBadValue},
		{"lowercase name", wrap(`<edit name="street"/>`), CodeBadValue},
		{"expression in braces", wrap(`<edit name="A" visible="{Count > 5}"/>`), CodeBadReference},
		{"lowercase reference", wrap(`<date name="A" max="{maxdate}"/>`), CodeBadReference},
		{"braces where a literal is required", wrap(`<choice name="A" multiple="{IsMany}"/>`), CodeBadReference},
		{"duplicate name", wrap(`<edit name="A"/><edit name="A"/>`), CodeDuplicateName},
		{"name used as handler", wrap(`<edit name="Save"/><button caption="x" onclick="Save"/>`), CodeNameConflict},
		{"reference with two types", wrap(`<edit name="A" visible="{X}"/><date name="B" max="{X}"/>`), CodeNameConflict},
		{"text in container", wrap(`hello`), CodeUnexpectedText},
		{"choice without items", wrap(`<choice name="A"/>`), CodeMissingAttribute},
		{"choice with both", wrap(`<choice name="A" source="S"><item value="x"/></choice>`), CodeConflict},
		{"choice value not listed", wrap(`<choice name="A" value="z"><item value="x"/></choice>`), CodeBadValue},
		{"following a control that is not a check", wrap(`<edit name="A"/><edit name="B" visible="{A}"/>`), CodeBadReference},
		{"element outside the vocabulary", wrap(`<marquee/>`), CodeUnknownElement},
		{"column without a field", wrap(`<grid name="T"><column caption="A"/></grid>`), CodeMissingAttribute},
		{"bad sort direction", wrap(`<grid name="T"><column field="A" sorted="up"/></grid>`), CodeBadValue},
		{"field named twice", wrap(`<grid name="T"><column field="A"/><column field="A"/></grid>`), CodeDuplicateName},
		{"grid without name", wrap(`<grid><column field="A"/></grid>`), CodeMissingAttribute},
		{"table is not an element any more (ADR 0044)", wrap(`<table name="T"><column field="A"/></table>`), CodeUnknownElement},
		{"control in a column", wrap(`<grid name="T"><column field="A"><edit/></column></grid>`), CodeMisplacedElement},
		{"editor option without a type", wrap(`<grid name="T"><column field="A" min="2"/></grid>`), CodeUnknownAttribute},
		{"option of another editor", wrap(`<grid name="T"><column field="A" type="date" decimals="2"/></grid>`), CodeUnknownAttribute},
		{"bad value of an editor option", wrap(`<grid name="T"><column field="A" type="date" min="5"/></grid>`), CodeBadValue},
		{"unknown editor", wrap(`<grid name="T"><column field="A" type="file"/></grid>`), CodeBadValue},
		{"items without a choice", wrap(`<grid name="T"><column field="A"><item value="a"/></column></grid>`), CodeConflict},
		{"choice without items in a column", wrap(`<grid name="T"><column field="A" type="choice"/></grid>`), CodeMissingAttribute},
		{"procedure with and without a row", wrap(`<grid name="T" onchange="X"><column field="A"/></grid><edit name="B" onchange="X"/>`), CodeNameConflict},
		{"sorting a grid edited in place", wrap(`<grid name="T" editing="always" sortable="true"><column field="A"/></grid>`), CodeConflict},
		{"pages in a grid edited in place", wrap(`<grid name="T" editing="always" pagesize="5"><column field="A"/></grid>`), CodeConflict},
		{"bad editing mode", wrap(`<grid name="T" editing="cells"><column field="A"/></grid>`), CodeBadValue},
		{"file with an update mode", wrap(`<file name="F" update="typing"/>`), CodeUnknownAttribute},
		{"note of an unknown kind", wrap(`<note as="html">x</note>`), CodeBadValue},
		{"two default buttons", wrap(`<button caption="a" default="true"/><button caption="b" default="true"/>`), CodeConflict},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(c.src))
			var errs Errors
			if !errors.As(err, &errs) {
				t.Fatalf("expected Errors, got %v", err)
			}
			for _, e := range errs {
				if e.Code == c.code {
					return
				}
			}
			t.Errorf("expected %s, got:\n%v", c.code, err)
		})
	}
}

// A reference to a name declared in the form is not a requirement on the program.
// REQ: FMT-003
func TestReferenceToDeclaredName(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><check name="Active" caption="a"/><edit name="A" visible="{Active}"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(form.Contract.Values) != 0 {
		t.Errorf("unexpected required values: %v", form.Contract.Values)
	}
	var b bytes.Buffer
	if err := form.HTML(&b, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `<div data-sf-node="A" hidden`) {
		t.Errorf("A should follow the unchecked Active and be hidden:\n%s", b.String())
	}
}

// REQ: HTML-004
func TestEscaping(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F" caption="A &lt;b&gt; &amp; &quot;c&quot;"><edit name="A" value="&lt;script&gt;" lines="3"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := form.HTML(&b, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "<script>") || strings.Contains(b.String(), "<b>") {
		t.Errorf("texts are not escaped:\n%s", b.String())
	}
}

// REQ: FMT-004
func TestGroupsStandSideBySide(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><group as="area" name="Both" visible="{Wide}">
<group caption="A"><edit name="X" caption="X"/></group><group caption="B"><edit name="Y" caption="Y"/></group></group></form>`))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := form.HTML(&b, &Values{Bools: map[string]bool{"Wide": false}}); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); !strings.Contains(got, "<div data-sf-vis=\"Both\" hidden class=\"sf-area\" data-sf-node=\"Both\">\n<div class=\"sf-hz\">") || strings.Count(got, `class="sf-group" data-sf-node=`) != 2 {
		t.Errorf("an area not rendered as a hideable row of two groups:\n%s", got)
	}
}

// The core names no element by name: everything it knows about a control it reads from the registry (point 19a,
// K7).
// REQ: API-004
func TestCoreNamesNoElement(t *testing.T) {
	core := []string{"sform.go", "html.go", "text.go", "layout.go", "arrange.go", "copy.go", "runtime.go", "skeleton.go", "controls.go", "errors.go"}
	for _, file := range core {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for name := range vocabulary {
			if name == "form" {
				continue // the form is a concept of the core
			}
			// The names of value types („date”, „number”) coincide with element names, so we look for comparisons of the
			// element kind and for registry lookups by name, not for every occurrence.
			asked := regexp.MustCompile(`(Kind|Element) [=!]= "` + name + `"|vocabulary\["` + name + `"\]`)
			if asked.Match(src) {
				t.Errorf("%s names the element %q; it should ask the registry", file, name)
			}
		}
	}
	// Every element can be drawn, and a named one has a type on the program side.
	for name, e := range vocabulary {
		_, named := e.attrs["name"]
		if named && name != "form" && !e.aside && e.goType == nil && e.bindField == nil {
			t.Errorf("<%s> can be named but has no type on the program side", name)
		}
		if e.control && e.input == nil {
			t.Errorf("<%s> is a value control without an input", name)
		}
	}
}

// REQ: RUN-001
func TestEveryNamedContainerBinds(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><group as="area" name="Both"><group name="G"><group as="area" name="Fs">
<row name="R"><edit name="A"/></row></group></group></group><group as="area" layout="tabbed" name="Ts"><group name="T" caption="t"/></group>
<buttons name="Bs"><button name="B" caption="b"/></buttons></form>`))
	if err != nil {
		t.Fatal(err)
	}
	type target struct {
		Both, G, Fs, R, Ts, T, Bs Panel
		A                         Edit
		B                         Button
	}
	if _, err := Bind(form, &target{}); err != nil {
		t.Fatal(err)
	}
}
