package xsdcheck

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/goxsdgo/xsd"
	"github.com/polestorm/goxsdgo/xsd11"
)

const root = ".."

// Plik, który biblioteka przyjmuje, przechodzi też schemat 1.1: asercje nie odrzucają niczego, co parser
// uważa za poprawne.
// REQ: FMT-009
func TestSchemaAcceptsEveryFormOfTheRepository(t *testing.T) {
	if _, err := Schema(); err != nil {
		t.Fatal(err)
	}
	count, took := 0, time.Duration(0)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".sform.xml") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if _, err := sform.Parse(strings.NewReader(string(data))); err != nil {
			return nil
		}
		count++
		start := time.Now()
		errs := Check(data)
		took += time.Since(start)
		for _, e := range errs {
			t.Errorf("%s: %v", path, e)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count < 40 {
		t.Errorf("only %d form files checked", count)
	}
	t.Logf("%d form files valid by the XSD 1.1 schema, %v in all", count, took)
}

// Reguła złamana w pliku: parser i schemat 1.1 odrzucają go z tym samym kodem i w tym samym wierszu. Reguły
// całego formularza (najwyżej jeden <debug>) schemat stawia na <form>, bo asercja widzi tylko swój element
// i to, co w nim; wiersz jest wtedy wierszem formularza.
// REQ: FMT-009
func TestSchemaAgreesWithTheParser(t *testing.T) {
	wrap := func(body string) string { return "<form name=\"F\">\n" + body + "\n</form>" }
	cases := []struct{ name, src, code string }{
		// Nazwy zaczynające się od „form:” to reguły całego formularza.
		{"type and onclick", wrap(`<button caption="a" type="save" onclick="Go"/>`), sform.CodeConflict},
		{"question option without a question", wrap(`<button caption="a" onclick="Go" confirmskip="true"/>`), sform.CodeConflict},
		{"same yes and no", wrap(`<button caption="a" onclick="Go" confirm="Sure?" confirmyes="X" confirmno="X"/>`), sform.CodeConflict},
		{"name and value in braces", wrap(`<edit name="A" value="{B}"/>`), sform.CodeConflict},
		{"date step without time", wrap(`<date name="A" step="15"/>`), sform.CodeConflict},
		{"time with min", wrap(`<date name="A" as="time" min="2026-01-01"/>`), sform.CodeConflict},
		{"time with a literal value", wrap(`<date name="A" as="datetime" value="2026-01-01"/>`), sform.CodeConflict},
		{"markdown in one line", wrap(`<edit name="A" format="markdown"/>`), sform.CodeConflict},
		{"collapsed without collapsible", wrap(`<group caption="G" collapsed="true"><edit name="A"/></group>`), sform.CodeConflict},
		{"collapsible without caption", wrap(`<group collapsible="true"><edit name="A"/></group>`), sform.CodeMissingAttribute},
		{"collapsible and tabbed", wrap(`<group caption="G" collapsible="true" layout="tabbed"><edit name="A" caption="A"/></group>`), sform.CodeConflict},
		{"dragselect alone", wrap(`<grid name="T" dragselect="true"><column field="A"/></grid>`), sform.CodeConflict},
		{"confirmdelete without deletable", wrap(`<grid name="T" confirmdelete="Delete?"><column field="A"/></grid>`), sform.CodeConflict},
		{"sorting with editing always", wrap(`<grid name="T" editing="always" sortable="true"><column field="A"/></grid>`), sform.CodeConflict},
		{"badge with a format", wrap(`<note as="badge" format="markdown">x</note>`), sform.CodeConflict},
		{"number step without a spinner", wrap(`<number name="A" step="2"/>`), sform.CodeConflict},
		{"ticks without a slider", wrap(`<number name="A" ticks="5"/>`), sform.CodeConflict},
		{"slider without max", wrap(`<number name="A" as="slider" min="0"/>`), sform.CodeMissingAttribute},
		{"source and items", wrap(`<choice name="A" source="S"><item value="x"/></choice>`), sform.CodeConflict},
		{"neither source nor items", wrap(`<choice name="A"/>`), sform.CodeMissingAttribute},
		{"many with a value", wrap(`<choice name="A" multiple="true" value="x"><item value="x"/></choice>`), sform.CodeConflict},
		{"slider with one item", wrap(`<choice name="A" as="slider"><item value="x"/></choice>`), sform.CodeConflict},
		{"repeated item", wrap(`<choice name="A"><item value="x"/><item value="x"/></choice>`), sform.CodeConflict},
		{"repeated sortlist item", wrap(`<sortlist name="A"><item value="x"/><item value="x"/></sortlist>`), sform.CodeConflict},
		{"repeated node", wrap(`<tree name="A"><node value="x"/><node value="x"/></tree>`), sform.CodeConflict},
		{"form: two debug logs", wrap(`<debug/><debug/>`), sform.CodeConflict},
		{"form: two default buttons", wrap(`<button caption="a" default="true"/><button caption="b" default="true"/>`), sform.CodeConflict},
		{"editor option without its type", wrap(`<grid name="T"><column field="A" min="2"/></grid>`), sform.CodeUnknownAttribute},
		{"unknown attribute", wrap(`<edit name="A" colour="red"/>`), sform.CodeUnknownAttribute},
		{"unknown element", wrap(`<blink/>`), sform.CodeUnknownElement},
		{"value out of its list", wrap(`<edit name="A" width="200px"/>`), sform.CodeBadValue},
		{"missing name of the form", "<form>\n</form>", sform.CodeMissingAttribute},
		{"wizard with a neighbour", wrap(`<edit name="E"/><wizard name="W"><page name="P1" caption="1"/><page name="P2" caption="2"/></wizard>`), sform.CodeConflict},
		{"wizard with one page", wrap(`<wizard name="W"><page name="P1" caption="1"/></wizard>`), sform.CodeMissingAttribute},
		{"due without a day", wrap(`<date name="A" as="time" duedays="3"/>`), sform.CodeConflict},
		{"lifecycle without stages", wrap(`<lifecycle name="A"/>`), sform.CodeMissingAttribute},
		{"duplicate name", wrap("<edit name=\"A\"/>\n<group caption=\"G\"><date name=\"A\"/></group>"), sform.CodeDuplicateName},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := sform.Parse(strings.NewReader(c.src))
			var parsed sform.Errors
			if !errors.As(err, &parsed) {
				t.Fatalf("the parser accepts it: %v", err)
			}
			line := 0
			for _, e := range parsed {
				if e.Code == c.code {
					line = e.Line
				}
			}
			if line == 0 {
				t.Fatalf("the parser gives no %s:\n%v", c.code, err)
			}
			schemaErrs := Check([]byte(c.src))
			for _, e := range schemaErrs {
				if e.Code == c.code {
					if strings.HasPrefix(c.name, "form: ") {
						line = 1
					}
					if e.Line != line {
						t.Errorf("the schema gives %s in line %d, the parser in line %d", c.code, e.Line, line)
					}
					return
				}
			}
			t.Errorf("the schema gives no %s; it gives:\n%v", c.code, schemaErrs)
		})
	}
}

// Włączone sprawdzanie nie zmienia wyniku Parse dla poprawnego pliku, a do błędów parsera nie dokłada
// drugiego z tym samym kodem.
// REQ: FMT-009
func TestEnable(t *testing.T) {
	if err := Enable(); err != nil {
		t.Fatal(err)
	}
	defer Disable()
	if _, err := sform.Parse(strings.NewReader(`<form name="F"><edit name="A"/></form>`)); err != nil {
		t.Fatal(err)
	}
	_, err := sform.Parse(strings.NewReader(`<form name="F"><grid name="T" dragselect="true"><column field="A"/></grid></form>`))
	var errs sform.Errors
	if !errors.As(err, &errs) || len(errs) != 1 || errs[0].Code != sform.CodeConflict {
		t.Errorf("want one sform.conflict, got %v", err)
	}
}

// Schemat danych generowany z formularza (sform.DataSchema, ADR 0061) przyjmuje dane każdego przykładu galerii
// i odrzuca wartość nie w swoim typie, nieznaną nazwę i nieznane pole wiersza.
// REQ: DATA-005
func TestDataSchema(t *testing.T) {
	compile := func(form *sform.Form) *xsd.Set {
		t.Helper()
		var b bytes.Buffer
		if err := sform.DataSchema(&b, form); err != nil {
			t.Fatal(err)
		}
		set, err := xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath()}.Compile(fstest.MapFS{"data.xsd": {Data: b.Bytes()}}, "data.xsd")
		if err != nil {
			t.Fatalf("%s: %v\n%s", form.Contract.FormName, err, b.String())
		}
		return set
	}
	samples, _ := filepath.Glob(filepath.Join(root, "cmd", "sformdemo", "gallery", "*.sform.xml"))
	if len(samples) < 40 {
		t.Fatalf("only %d samples", len(samples))
	}
	for _, path := range samples {
		src, _ := os.ReadFile(path)
		form, err := sform.Parse(bytes.NewReader(src))
		if err != nil {
			t.Fatal(path, err)
		}
		set := compile(form)
		data, err := os.ReadFile(strings.TrimSuffix(path, ".sform.xml") + ".sdata.xml")
		if err != nil {
			t.Fatal(err)
		}
		errs, err := set.Validate(bytes.NewReader(data))
		if err != nil {
			t.Fatal(path, err)
		}
		for _, e := range errs {
			t.Errorf("%s data, line %d: %s %s", filepath.Base(path), e.Line, e.Code, e.Message)
		}
	}
	form, err := sform.Parse(strings.NewReader(`<form name="F">
  <edit name="Title"/>
  <number name="Budget"/>
  <date name="Due"/>
  <choice name="Kind"><item value="a" caption="A"/><item value="b" caption="B"/></choice>
  <grid name="Rows"><column field="Hours" type="number"/></grid>
  <file name="Scan"/>
</form>`))
	if err != nil {
		t.Fatal(err)
	}
	set := compile(form)
	head := `<data xmlns="urn:polestorm:sform:data" form="F">` + "\n"
	good := head + `<value name="Title">x</value><value name="Budget">12.50</value><value name="Due">2027-01-15</value><value name="Kind">b</value><value name="Rows"><row><field name="Hours">2</field></row></value><value name="Scan"><field name="name">a.txt</field><field name="data" contentref="c1" size="2"/></value><content id="c1">b2s=</content></data>`
	if errs, _ := set.Validate(strings.NewReader(good)); len(errs) > 0 {
		t.Errorf("good data refused: %v", errs)
	}
	for _, bad := range []string{
		`<value name="Budget">12,50</value>`,
		`<value name="Due">15.01.2027</value>`,
		`<value name="Kind">c</value>`,
		`<value name="Nothing">x</value>`,
		`<value name="Rows"><row><field name="Colour">red</field></row></value>`,
		`<value name="Rows"><row><field name="Hours">two</field></row></value>`,
		`<value name="Title">x</value><value name="Title">y</value>`,
		`<value name="Scan"><field name="data" contentref="c9" size="2"/></value>`,
		`<value name="Scan"><field name="data" contentref="c1"/></value><content id="c1">b2s=</content>`,
		`<value name="Scan"><field name="data">b2s=</field></value>`,
		`<content id="c1">b2s=</content><content id="c1">b2s=</content>`,
	} {
		errs, _ := set.Validate(strings.NewReader(head + bad + "</data>"))
		if len(errs) == 0 {
			t.Errorf("%s: accepted", bad)
		} else if errs[0].Line != 2 {
			t.Errorf("%s: line %d, want 2", bad, errs[0].Line)
		}
	}
}

// Dokument danych na końcu <form> (ADR 0061 pkt 16) jest poprawny dla schematu formularza, także obok
// <wizard>, który musi być jedyną kontrolką; dane przed kontrolkami schemat odrzuca, jak parser.
// REQ: DATA-008
func TestSchemaAcceptsInlineData(t *testing.T) {
	good := `<form name="F">
  <wizard name="W"><page name="P1" caption="1"><edit name="A"/></page><page name="P2" caption="2"/></wizard>
  <data xmlns="urn:polestorm:sform:data"><value name="A">x</value></data>
</form>`
	if _, err := sform.Parse(strings.NewReader(good)); err != nil {
		t.Fatal(err)
	}
	if errs := Check([]byte(good)); len(errs) > 0 {
		t.Errorf("the schema refuses data at the end of the form: %v", errs)
	}
	bad := "<form name=\"F\">\n<data xmlns=\"urn:polestorm:sform:data\"/>\n<edit name=\"A\"/>\n</form>"
	if _, err := sform.Parse(strings.NewReader(bad)); err == nil {
		t.Error("the parser accepts data before the controls")
	}
	if errs := Check([]byte(bad)); len(errs) == 0 {
		t.Error("the schema accepts data before the controls")
	}
}
