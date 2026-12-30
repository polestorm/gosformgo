package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// REQ: TXT-009
// TestTextCommand: the text command draws a file in the given width and character set; colours only on request.
func TestTextCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "order.sform.xml")
	if err := os.WriteFile(path, []byte(`<form name="Order" caption="Zamówienie"><edit caption="Uwagi" value="{Note}"/></form>`), 0o644); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(t.TempDir(), "values.json")
	if err := os.WriteFile(data, []byte(`{"Note": "pilne"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run("text", []string{"-width", "40", "-unicode", "-data", data, path}, &out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{"Zamówienie\n", "══════════", "Uwagi", "pilne"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in\n%s", want, text)
		}
	}
	for i, line := range strings.Split(text, "\n") {
		if n := len([]rune(line)); n > 40 {
			t.Errorf("line %d is %d wide", i+1, n)
		}
	}
	if strings.Contains(text, "\x1b") {
		t.Error("colours without -color")
	}
	out.Reset()
	if err := run("text", []string{"-color", path}, &out); err != nil || !strings.Contains(out.String(), "\x1b[1mZamówienie") {
		t.Errorf("-color: %v\n%s", err, out.String())
	}
}

// REQ: DATA-006
// TestDataCommands: data prints the preview data, check checks a data document against the form, dataschema
// gives the XSD 1.1 schema of the data.
func TestDataCommands(t *testing.T) {
	dir := t.TempDir()
	form := filepath.Join(dir, "f.sform.xml")
	if err := os.WriteFile(form, []byte(`<form name="F"><number name="Budget" value="12.5"/></form>`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run("data", []string{form}, &out); err != nil || !strings.Contains(out.String(), `<value name="Budget">12.5</value>`) {
		t.Fatalf("data: %v\n%s", err, out.String())
	}
	good := filepath.Join(dir, "good.sdata.xml")
	os.WriteFile(good, []byte(out.String()), 0o644)
	out.Reset()
	if err := run("check", []string{form, good}, &out); err != nil {
		t.Error(err)
	}
	bad := filepath.Join(dir, "bad.sdata.xml")
	os.WriteFile(bad, []byte(`<data xmlns="urn:polestorm:sform:data"><value name="Budget">12,5</value></data>`), 0o644)
	if err := run("check", []string{form, bad}, &out); err == nil || !strings.Contains(err.Error(), "sform.data-value") {
		t.Errorf("bad data: %v", err)
	}
	out.Reset()
	if err := run("dataschema", []string{form}, &out); err != nil || !strings.Contains(out.String(), `test="@name = 'Budget'"`) {
		t.Errorf("dataschema: %v\n%s", err, out.String())
	}
}
