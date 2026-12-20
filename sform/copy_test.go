package sform

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

const copyForm = `<form name="Order" caption="Zamówienie" copyable="true">
  <group caption="Klient" copyable="true">
    <edit name="Customer" caption="Nazwa"/>
  </group>
  <group caption="Bez kopiowania">
    <edit name="Other" caption="Inne"/>
  </group>
  <group as="area" layout="tabbed">
    <group caption="Dostawa" copyable="true"><edit name="Street" caption="Ulica"/></group>
    <group caption="Płatność"><edit name="Account" caption="Konto"/></group>
  </group>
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

// REQ: TXT-010
// TestCopyShowsOpenTab: kopia całego formularza zaczyna zakładki od paska, w którym otwarta stoi w nawiasach,
// a każda zakładka ma niżej własną ramkę ze swoją nazwą.
func TestCopyShowsOpenTab(t *testing.T) {
	c := startPreview(t, Preview{}, copyForm)
	key := regexp.MustCompile(`data-sf-copy="([^"]+)"`).FindStringSubmatch(c.get("/"))[1]
	c.arg = "80"
	got := c.send("copy", key, nil).Text
	strip := strings.Index(got, "⟦ Dostawa ⟧  Płatność")
	first, second := strings.Index(got, "┌─ Dostawa ─"), strings.Index(got, "┌─ Płatność ─")
	if strip < 0 || first < strip || second < first || strings.Count(got, "⟦") != 1 {
		t.Errorf("the tabs in a copy of the form:\n%s", got)
	}
}

// REQ: TXT-005
// TestDisabledContainerCaption: wyłączona zakładka ma w HTML przygaszoną nazwę (data-sf-off, także gdy program
// przełączy stan w trakcie), a w tekście znacznik [off] w pasku zakładek.
func TestDisabledContainerCaption(t *testing.T) {
	src := `<form name="Tabs">
  <check name="Allow" caption="Kontakt dostępny" value="true"/>
  <group as="area" layout="tabbed">
    <group caption="Dane"><edit name="Name" caption="Nazwa"/></group>
    <group caption="Kontakt" enabled="{Allow}"><edit name="Phone" caption="Telefon"/></group>
  </group>
</form>`
	c := startPreview(t, Preview{}, src)
	label := regexp.MustCompile(`<label data-sf-vis="([^"]+)"[^>]*class="sf-tab-label"[^>]*>Kontakt`)
	m := label.FindStringSubmatch(c.get("/"))
	if m == nil {
		t.Fatal("no tab label Kontakt")
	}
	if strings.Contains(m[0], "data-sf-off") {
		t.Error("an enabled tab is greyed")
	}
	resp := c.send("change", "Allow", map[string]any{"Allow": false})
	if !slices.Contains(resp.Hidden, hiddenPatch{m[1], false, true}) {
		t.Errorf("turning the tab off sends no patch: %+v", resp.Hidden)
	}
	if !label.MatchString(c.get("/")) || !strings.Contains(label.FindString(c.get("/")), "data-sf-off") {
		t.Error("a disabled tab is not greyed")
	}

	form, err := Parse(strings.NewReader(strings.Replace(src, `enabled="{Allow}"`, `enabled="false"`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	for uni, want := range map[bool]string{false: "[ Dane ]  Kontakt [off]", true: "⟦ Dane ⟧  Kontakt [off]"} {
		if got := form.text(staticState{&Values{}, form}, TextOptions{Width: 80, Unicode: uni}); !strings.Contains(got, want) {
			t.Errorf("unicode=%v: no %q in\n%s", uni, want, got)
		}
	}
}
