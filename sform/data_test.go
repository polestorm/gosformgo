package sform

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func dataBytes(t *testing.T, d *Data) []byte {
	t.Helper()
	var b bytes.Buffer
	if _, err := d.WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func mustParseFile(t *testing.T, path string) *Form {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	form, err := Parse(f)
	if err != nil {
		t.Fatal(path, err)
	}
	return form
}

// TestGalleryDataRoundTrip: example data loaded into the preview comes back from the window to the byte (ADR 0061).
func TestGalleryDataRoundTrip(t *testing.T) { // REQ: DATA-001
	samples, _ := filepath.Glob(filepath.Join("..", "cmd", "sformdemo", "gallery", "*.sform.xml"))
	if len(samples) == 0 {
		t.Fatal("the gallery is not here")
	}
	for _, path := range samples {
		dataPath := strings.TrimSuffix(path, ".sform.xml") + ".sdata.xml"
		src, err := os.ReadFile(dataPath)
		if err != nil {
			t.Errorf("%s: no data file: %v", filepath.Base(path), err)
			continue
		}
		d, err := ReadData(bytes.NewReader(src))
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(dataPath), err)
			continue
		}
		form := mustParseFile(t, path)
		rt, err := Preview{Data: d}.Run(form)
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(dataPath), err)
			continue
		}
		// Lookup records are supplied by the program on request, so the window does not return them; the rest comes
		// back to the byte.
		want := src
		finders := map[string]bool{}
		for _, f := range form.Contract.Finders {
			finders[finderData(f)] = true
		}
		kept := d.Values[:0]
		for _, v := range d.Values {
			if !finders[v.Name] {
				kept = append(kept, v)
			}
		}
		if len(kept) < len(d.Values) {
			d.Values = kept
			want = dataBytes(t, d)
		}
		if got := dataBytes(t, (&Window{rt: rt}).Data()); !bytes.Equal(got, want) {
			t.Errorf("%s: the data does not come back as it was:\n%s", filepath.Base(dataPath), got)
		}
	}
}

func TestReadDataProblems(t *testing.T) { // REQ: DATA-002
	cases := []struct{ src, code string }{
		{`<data/>`, CodeData},
		{`<data xmlns="urn:x"/>`, CodeData},
		{`<form xmlns="urn:polestorm:sform:data"/>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><value>x</value></data>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><value name="A"/><value name="A"/></data>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><value name="A"><row/><item/></value></data>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data" colour="red"/>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><value name="A">`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><value name="A" contentref="c1" size="2"/></data>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><value name="A" contentref="c1"/><content id="c1">b2s=</content></data>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><value name="A" contentref="c1" size="3"/><content id="c1">b2s=</content></data>`, CodeDataValue},
		{`<data xmlns="urn:polestorm:sform:data"><value name="A" contentref="c1" size="2">b2s=</value><content id="c1">b2s=</content></data>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><value name="A" contentref="c1" size="2"/><content id="c1">b2s=</content><content id="c1">b2s=</content></data>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><value name="A"/><content id="c1">b2s=</content></data>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><content id="c1">b2s=</content><value name="A" contentref="c1" size="2"/></data>`, CodeData},
		{`<data xmlns="urn:polestorm:sform:data"><value name="A" contentref="c1" size="2"/><content id="c1">!!</content></data>`, CodeDataValue},
		{"<data xmlns=\"urn:polestorm:sform:data\">" + strings.Repeat("<value name=\"A\"><row>", 20) + "</row></value></data>", CodeDataTooDeep},
	}
	for _, c := range cases {
		_, err := ReadData(strings.NewReader(c.src))
		var es Errors
		if !errors.As(err, &es) || es[0].Code != c.code {
			t.Errorf("%s: got %v, want %s", c.src, err, c.code)
		}
	}
}

const dataForm = `<form name="F">
  <edit name="Title" caption="Tytuł"/>
  <number name="Budget" caption="Budżet"/>
  <date name="Due" caption="Termin"/>
  <check name="Urgent" caption="Pilne"/>
  <choice name="Kind" caption="Rodzaj"><item value="a" caption="A"/><item value="b" caption="B"/></choice>
  <grid name="Actions" editable="true">
    <column field="Action" caption="Działanie"/>
    <column field="Hours" caption="Godziny" type="number"/>
  </grid>
  <tree name="Units"><column field="Unit" caption="Jednostka"/></tree>
</form>`

func TestLoadData(t *testing.T) { // REQ: DATA-003
	form, err := Parse(strings.NewReader(dataForm))
	if err != nil {
		t.Fatal(err)
	}
	src := `<?xml version="1.0" encoding="UTF-8"?>
<data xmlns="urn:polestorm:sform:data" form="F" at="2027-01-10">
  <value name="Title">Audyt &lt;dostawcy&gt;</value>
  <value name="Budget">1250.50</value>
  <value name="Due">2027-01-15</value>
  <value name="Urgent">true</value>
  <value name="Kind">b</value>
  <value name="Actions">
    <row><field name="Action">Przegląd</field><field name="Hours">2.5</field></row>
    <row><field name="Action">Wizyta</field><field name="Hours">6</field></row>
  </value>
  <value name="Units">
    <row>
      <field name="Unit">Zarząd</field>
      <row><field name="Unit">Jakość</field></row>
      <row>
        <field name="Unit">Produkcja</field>
        <row><field name="Unit">Montaż</field></row>
      </row>
    </row>
  </value>
</data>
`
	d, err := ReadData(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	rt, err := Preview{Data: d}.Run(form)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(dataBytes(t, (&Window{rt: rt}).Data())); got != src {
		t.Errorf("got\n%s\nwant\n%s", got, src)
	}
	html := rt.render().html
	for _, want := range []string{"Audyt &lt;dostawcy&gt;", "Montaż", "Wizyta"} {
		if !strings.Contains(html, want) {
			t.Errorf("the form does not show %q", want)
		}
	}

	bad := []struct{ value, code string }{
		{`<value name="Nothing">x</value>`, CodeDataName},
		{`<value name="Budget">1 250,50</value>`, CodeDataValue},
		{`<value name="Due">15.01.2027</value>`, CodeDataValue},
		{`<value name="Urgent">yes</value>`, CodeDataValue},
		{`<value name="Actions"><row><field name="Colour">red</field></row></value>`, CodeDataName},
		{`<value name="Title"><item>a</item></value>`, CodeDataValue},
		{`<value name="Kind">s</value>`, CodeDataValue},
		{`<value name="Actions"><row><field name="action">x</field></row></value>`, CodeDataName}, // names exactly as in the schema
	}
	for _, c := range bad {
		d, err := ReadData(strings.NewReader(`<data xmlns="urn:polestorm:sform:data">` + "\n" + c.value + `</data>`))
		if err != nil {
			t.Fatal(err)
		}
		_, err = Preview{Data: d}.Run(form)
		var es Errors
		if !errors.As(err, &es) || es[0].Code != c.code || es[0].Line != 2 {
			t.Errorf("%s: got %v, want %s on line 2", c.value, err, c.code)
		}
	}
	d, _ = ReadData(strings.NewReader(`<data xmlns="urn:polestorm:sform:data" form="G"/>`))
	if _, err := (Preview{Data: d}).Run(form); err == nil {
		t.Error("data of another form was taken")
	}
}

type dataLine struct {
	Action string
	Hours  *Decimal
}

type dataUnit struct {
	ID     int `sform:"key"`
	Parent int `sform:"parent"`
	Unit   string
}

type dataSupplier struct{ Name, City string }

type dataTarget struct {
	Title    Edit
	Budget   Number
	Actions  Grid[dataLine]
	Units    Tree[dataUnit]
	Supplier Lookup[dataSupplier]
}

// Data in a Go program's struct: own row types, an empty cell as nil, the program's tree key stays.
func TestDataInGoProgram(t *testing.T) { // REQ: DATA-003
	form, err := Parse(strings.NewReader(`<form name="F">
  <edit name="Title"/>
  <number name="Budget"/>
  <grid name="Actions"><column field="Action"/><column field="Hours" type="number"/></grid>
  <tree name="Units"><column field="Unit"/></tree>
  <lookup name="Supplier"><column field="Name"/><column field="City"/></lookup>
</form>`))
	if err != nil {
		t.Fatal(err)
	}
	var target dataTarget
	rt, err := Bind(form, &target)
	if err != nil {
		t.Fatal(err)
	}
	src := `<?xml version="1.0" encoding="UTF-8"?>
<data xmlns="urn:polestorm:sform:data" form="F" at="2027-01-10">
  <value name="Title">Audyt</value>
  <value name="Actions">
    <row><field name="Action">Przegląd</field><field name="Hours">2.5</field></row>
    <row><field name="Action">Wizyta</field></row>
  </value>
  <value name="Units">
    <row>
      <field name="ID">10</field>
      <field name="Unit">Zarząd</field>
      <row><field name="ID">20</field><field name="Unit">Jakość</field></row>
    </row>
  </value>
  <value name="Supplier">
    <field name="Name">Plastpol</field>
    <field name="City">Kalisz</field>
  </value>
</data>
`
	d, err := ReadData(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	w := &Window{rt: rt}
	if err := w.LoadData(d); err != nil {
		t.Fatal(err)
	}
	if target.Actions.Rows[1].Hours != nil || target.Actions.Rows[0].Hours.String() != "2.5" {
		t.Errorf("rows: %+v", target.Actions.Rows)
	}
	if u := target.Units.Rows; len(u) != 2 || u[1].Parent != 10 || u[1].ID != 20 {
		t.Errorf("tree: %+v", u)
	}
	if !target.Supplier.Chosen || target.Supplier.Row.City != "Kalisz" || !target.Budget.Empty {
		t.Errorf("lookup %+v, budget %+v", target.Supplier, target.Budget)
	}
	rt.today = func() time.Time { return time.Date(2027, 1, 10, 0, 0, 0, 0, time.Local) }
	if got := string(dataBytes(t, w.Data())); got != src {
		t.Errorf("got\n%s", got)
	}
	// An empty entry empties the control, a missing entry leaves it.
	d, _ = ReadData(strings.NewReader(`<data xmlns="urn:polestorm:sform:data"><value name="Supplier"/><value name="Actions"/></data>`))
	if err := w.LoadData(d); err != nil {
		t.Fatal(err)
	}
	if target.Supplier.Chosen || len(target.Actions.Rows) != 0 || target.Title.Value != "Audyt" {
		t.Errorf("after the empty values: %+v %+v %q", target.Supplier, target.Actions.Rows, target.Title.Value)
	}
}

// A preview without data draws from the sample data (ADR 0061 point 17, variant C): what it shows is exactly
// SampleData, and the same data loaded explicitly give the same page.
// REQ: DATA-007
func TestPreviewRunsOnSampleData(t *testing.T) {
	samples, _ := filepath.Glob(filepath.Join("..", "cmd", "sformdemo", "gallery", "*.sform.xml"))
	if len(samples) == 0 {
		t.Fatal("the gallery is not here")
	}
	for _, path := range samples {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		form, err := Parse(bytes.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		sample, err := Preview{}.SampleData(form)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		var want, got bytes.Buffer
		sample.WriteTo(&want)
		rt, err := Preview{}.Run(form)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		// Both documents take the moment from the clock; on a slow machine (the race detector in CI) they can fall on two
		// seconds, so the comparison is about the values.
		shown := rt.Data()
		shown.At = sample.At
		shown.WriteTo(&got)
		if got.String() != want.String() {
			t.Errorf("%s: the preview does not show its sample data:\n%s\nwant:\n%s", filepath.Base(path), got.String(), want.String())
			continue
		}
		explicit, err := Preview{Data: sample}.Run(form)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		strip := func(rt *Runtime) string { return strings.ReplaceAll(rt.render().html, rt.token, "") }
		if a, b := strip(rt), strip(explicit); a != b {
			for i := range min(len(a), len(b)) {
				if a[i] != b[i] {
					t.Errorf("%s: the preview without data differs from the preview on its sample data at:\n%s\n%s", filepath.Base(path), a[max(0, i-80):min(len(a), i+80)], b[max(0, i-80):min(len(b), i+80)])
					break
				}
			}
		}
	}
}
