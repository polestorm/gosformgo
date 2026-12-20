package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// REQ: TXT-009
// TestTextCommand: polecenie text rysuje plik w podanej szerokości i zestawie znaków; kolory tylko na życzenie.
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
