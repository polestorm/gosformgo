package sform

import (
	"regexp"
	"strings"
	"testing"
)

const copyForm = `<form name="Order" caption="Zamówienie" copyable="true">
  <group caption="Klient" copyable="true">
    <edit name="Customer" label="Nazwa"/>
  </group>
  <group caption="Bez kopiowania">
    <edit name="Other" label="Inne"/>
  </group>
  <tabs>
    <tab caption="Dostawa" copyable="true"><edit name="Street" label="Ulica"/></tab>
    <tab caption="Płatność"><edit name="Account" label="Konto"/></tab>
  </tabs>
</form>`

// REQ: TXT-010
// TestCopyAsText: kontener z copyable ma w żywym oknie przycisk kopiowania; zdarzenie "copy" przyjmuje wartości
// strony i oddaje tekst tylko tego kontenera, w szerokości ze strony (najwyżej 120 znaków), w Unicode. Cały
// formularz ma wszystkie zakładki po kolei. Bez copyable nie ma ani przycisku, ani tekstu.
func TestCopyAsText(t *testing.T) {
	c := startPreview(t, Preview{}, copyForm)
	page := c.get("/")
	keys := map[string]string{}
	for _, m := range regexp.MustCompile(`data-sf-copy="([^"]+)"[^>]*aria-label="Kopiuj jako tekst: ([^"]+)"|data-sf-copy="([^"]+)"[^>]*aria-label="Copy as text: ([^"]+)"`).FindAllStringSubmatch(page, -1) {
		keys[m[2]+m[4]] = m[1] + m[3]
	}
	if len(keys) != 3 || keys["Zamówienie"] == "" || keys["Klient"] == "" || keys["Dostawa"] == "" {
		t.Fatalf("copy buttons: %v", keys)
	}
	copyOf := func(key, width string, values map[string]any) string {
		c.arg = width
		return c.send("copy", key, values).Text
	}
	got := copyOf(keys["Klient"], "50", map[string]any{"Customer": "Nowak i Synowie", "Other": "ukryte w innej grupie"})
	if !strings.Contains(got, "─ Klient ─") || !strings.Contains(got, "Nowak i Synowie") || strings.Contains(got, "Inne") || strings.Contains(got, "Zamówienie") {
		t.Errorf("the group as text:\n%s", got)
	}
	for i, line := range strings.Split(strings.TrimSuffix(got, "\n"), "\n") {
		if cells(line) > 50 {
			t.Errorf("line %d is %d wide", i+1, cells(line))
		}
	}
	whole := copyOf(keys["Zamówienie"], "999", nil)
	for _, want := range []string{"Zamówienie\n", "Klient", "Bez kopiowania", "Ulica", "Konto", "ukryte w innej grupie"} {
		if !strings.Contains(whole, want) {
			t.Errorf("the whole form has no %q:\n%s", want, whole)
		}
	}
	if w := cells(strings.SplitN(whole, "\n", 3)[1]); w > copyWidthMax || strings.Contains(whole, "\x1b") {
		t.Errorf("the copy is %d wide or has colours", w)
	}
	if tab := copyOf(keys["Dostawa"], "60", nil); !strings.Contains(tab, "Dostawa") || !strings.Contains(tab, "Ulica") || strings.Contains(tab, "Konto") {
		t.Errorf("the tab as text:\n%s", tab)
	}
	if got := copyOf("Other", "60", nil); got != "" {
		t.Errorf("a control without copyable gave a text: %q", got)
	}

	// Plik bez programu (Form.Page) nie ma przycisków: nie ma kto złożyć tekstu.
	form, err := Parse(strings.NewReader(copyForm))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := form.Page(&b, nil, "pl"); err != nil || strings.Contains(b.String(), "data-sf-copy") {
		t.Errorf("a static page has copy buttons (%v)", err)
	}
}
