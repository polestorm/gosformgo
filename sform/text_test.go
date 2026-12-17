package sform

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// Przykłady z galerii, które odbiorca tekstowy rysuje w etapie 1 (ADR 0035).
// REQ: TXT-001
// TestTextGolden rysuje każdy przykład galerii z danymi podglądu (tymi, które pokazuje /play/), w dwóch
// szerokościach i obu zestawach znaków, ze stałą chwilą zamiast zegara.
func TestTextGolden(t *testing.T) {
	was := clock
	clock = func() time.Time { return time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local) }
	defer func() { clock = was }()
	samples, err := filepath.Glob(filepath.Join("..", "cmd", "sformdemo", "gallery", "*.sform.xml"))
	if err != nil || len(samples) == 0 {
		t.Fatal("no gallery samples", err)
	}
	for _, path := range samples {
		sample := strings.TrimSuffix(filepath.Base(path), ".sform.xml")
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		form, err := Parse(strings.NewReader(string(src)))
		if err != nil {
			t.Fatalf("%s: %v", sample, err)
		}
		draw := func(o TextOptions) string {
			rt, err := Preview{Bools: Preview{}.Defaults(form)}.Run(form)
			if err != nil {
				t.Fatalf("%s: %v", sample, err)
			}
			return rt.text(o)
		}
		for _, w := range []int{80, 48} {
			for _, uni := range []bool{false, true} {
				set := "ascii"
				if uni {
					set = "unicode"
				}
				o := TextOptions{Width: w, Unicode: uni}
				got := draw(o)
				if again := draw(o); again != got {
					t.Errorf("%s: the same form gives two different texts", sample)
				}
				for i, line := range strings.Split(got, "\n") {
					if cells(line) > w {
						t.Errorf("%s at %d: line %d is %d wide", sample, w, i+1, cells(line))
					}
				}
				golden := filepath.Join("testdata", "text", fmt.Sprintf("%s-%d.%s.txt", sample, w, set))
				if *update {
					if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				want, err := os.ReadFile(golden)
				if err != nil {
					t.Fatalf("%v (run go test ./sform -update)", err)
				}
				if got != string(want) {
					t.Errorf("%s differs from the golden file:\n%s", golden, got)
				}
			}
		}
	}
}

// REQ: TXT-007
// TestTextDrawsEveryElement: każdy element, który może stać w treści albo być kontrolką, rysuje się tekstem sam.
func TestTextDrawsEveryElement(t *testing.T) {
	for kind, spec := range vocabulary {
		if (spec.flow || spec.control) && spec.drawText == nil && spec.drawTextInput == nil {
			t.Errorf("<%s> has no text drawing (drawText or drawTextInput)", kind)
		}
	}
}

// checkText sprawdza tekst formularza w kilku szerokościach: żaden wiersz nie jest za szeroki, a w ASCII
// znak spoza ASCII pochodzi tylko z tekstu formularza. Woła go checkForm, więc także FuzzForm i losowe formularze.
func checkText(form *Form, xml string) string {
	allowed := map[rune]bool{}
	for _, r := range xml {
		allowed[r] = true
	}
	for _, n := range form.order {
		for _, v := range n.attrs {
			for _, r := range v.Raw {
				allowed[r] = true
			}
		}
		for _, r := range n.Text {
			allowed[r] = true
		}
	}
	rt, _ := Preview{Bools: Preview{}.Defaults(form)}.Run(form) // formularz, którego program nie zbuduje, rysuje się tylko z pliku
	for _, w := range []int{0, 1, minTextWidth, 27 + len(xml)%60, 120, 61} {
		for _, uni := range []bool{false, true} {
			out := form.text(staticState{&Values{}, form}, TextOptions{Width: w, Unicode: uni})
			if rt != nil && w%2 == 1 { // okno z danymi podglądu, w części szerokości
				out = rt.text(TextOptions{Width: w, Unicode: uni})
			}
			if !utf8.ValidString(out) {
				return "the text is not valid UTF-8"
			}
			limit := max(w, minTextWidth)
			if w == 0 {
				limit = defaultTextWidth
			}
			for i, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
				if cells(line) > limit {
					return fmt.Sprintf("line %d is %d characters wide, more than %d (unicode=%v):\n%s", i+1, cells(line), limit, uni, out)
				}
				if uni {
					continue
				}
				for _, r := range line {
					if r >= utf8.RuneSelf && !allowed[r] && r != utf8.RuneError {
						return fmt.Sprintf("the ASCII text has %q, which is not in the form:\n%s", r, out)
					}
				}
			}
		}
	}
	return ""
}

// REQ: TXT-002
// REQ: TXT-003
func TestTextWidth(t *testing.T) {
	for _, xml := range seedForms(t) {
		form, err := Parse(strings.NewReader(xml))
		if err != nil {
			t.Fatal(err)
		}
		if msg := checkText(form, xml); msg != "" {
			t.Errorf("%s: %s", form.Contract.FormName, msg)
		}
	}
	// Długie słowa, szerokie znaki i znaki łączące w polu, które ledwie się mieści.
	xml := `<form name="Wide" caption="Ｗｉｄｅ ｔｉｔｌｅ 文字文字文字文字文字文字文字文字文字文字文字文字文字文字">
  <panels>
    <group caption="Bardzo-długie-słowo-bez-spacji-które-trzeba-podzielić-na-kawałki">
      <fields columns="3">
        <edit name="A" label="Ąę̃ śćź 漢字漢字漢字" value="漢字漢字漢字漢字漢字漢字漢字漢字漢字漢字漢字漢字漢字"/>
        <edit name="B" label="B" lines="3" value="a&#10;b&#10;c&#10;d&#10;e"/>
        <number name="C" label="C" unit="漢字漢字漢字漢字漢字漢字" value="12"/>
      </fields>
    </group>
    <group caption="Druga"><note>krótko</note></group>
  </panels>
</form>`
	form, err := Parse(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	for w := 1; w <= 130; w++ {
		for _, uni := range []bool{false, true} {
			out := form.text(staticState{&Values{}, form}, TextOptions{Width: w, Unicode: uni})
			for _, line := range strings.Split(out, "\n") {
				if cells(line) > max(w, minTextWidth) {
					t.Fatalf("width %d: %q is %d wide", w, line, cells(line))
				}
			}
		}
	}
}

// REQ: TXT-004
func TestTextResponsive(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="Two">
  <panels>
    <group caption="Lewa"><fields><edit name="A" label="Nazwa"/></fields></group>
    <group caption="Prawa"><fields><edit name="B" label="Opis"/></fields></group>
  </panels>
</form>`))
	if err != nil {
		t.Fatal(err)
	}
	draw := func(w int) []string {
		return strings.Split(form.text(staticState{&Values{}, form}, TextOptions{Width: w}), "\n")
	}
	// Dwie kolumny po co najmniej 18rem (36 znaków) i odstęp: 74 znaki.
	if wide := draw(74); !strings.Contains(wide[0], "Lewa") || !strings.Contains(wide[0], "Prawa") {
		t.Errorf("at 74 characters the groups should stand side by side:\n%s", strings.Join(wide, "\n"))
	}
	narrow := draw(73)
	if strings.Contains(narrow[0], "Prawa") {
		t.Errorf("at 73 characters the groups should stand one under another:\n%s", strings.Join(narrow, "\n"))
	}
	// Od 34rem (68 znaków) etykieta stoi obok pola, poniżej idzie nad pole, jak przy wąskiej stronie.
	if !strings.Contains(narrow[1], "Nazwa") || !strings.Contains(narrow[1], "[") {
		t.Errorf("at 73 characters the label should stand next to the field:\n%s", strings.Join(narrow, "\n"))
	}
	if small := draw(60); strings.Contains(small[1], "[") || !strings.Contains(small[2], "[") {
		t.Errorf("at 60 characters the label should stand above the field:\n%s", strings.Join(small, "\n"))
	}
}

// Liczby układu z layout.go są tymi samymi liczbami, których używa arkusz.
// REQ: TXT-004
func TestLayoutMatchesStylesheet(t *testing.T) {
	css := Stylesheet()
	for _, want := range []string{
		fmt.Sprintf("minmax(min(%drem, 100%%), 1fr)", panelMinRem),
		fmt.Sprintf("@media (max-width: %drem)", narrowPageRem),
		fmt.Sprintf(".sf-number { width: %drem;", numberRem),
		fmt.Sprintf(".sf-block.sf-w-narrow { max-width: %drem; }", narrowRem),
	} {
		if !strings.Contains(css, want) {
			t.Errorf("the stylesheet does not say %q", want)
		}
	}
}

// REQ: TXT-005
func TestTextStates(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="States">
  <fields>
    <edit name="Read" label="Czytaj" value="widać" readonly="true"/>
    <edit name="Off" label="Wyłączone" value="blado" enabled="false"/>
    <edit name="Gone" label="Ukryte" value="nie widać" visible="false"/>
  </fields>
  <buttons><button name="No" caption="Nie" enabled="false"/></buttons>
</form>`))
	if err != nil {
		t.Fatal(err)
	}
	for set, want := range map[bool][]string{
		false: {"Czytaj     widać\n", "Wyłączone  [blado.", "[. Nie .]"},
		true:  {"Czytaj     widać\n", "Wyłączone  ┆blado ", "┆ Nie ┆"},
	} {
		out := form.text(staticState{&Values{}, form}, TextOptions{Width: 80, Unicode: set})
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("unicode=%v: no %q in\n%s", set, w, out)
			}
		}
		if strings.Contains(out, "Ukryte") || strings.Contains(out, "nie widać") {
			t.Errorf("unicode=%v: a hidden field is drawn:\n%s", set, out)
		}
	}
}

// Wartość, która się nie mieści, nie zmienia kształtu formularza: pole kończy się wielokropkiem z numerem,
// a pełny tekst stoi w przypisie pod formularzem, ze ścieżką z podpisów.
// REQ: TXT-006
func TestTextFootnotes(t *testing.T) {
	const tmpl = `<form name="Order%[5]s" caption="Zamówienie">
  <group caption="Dodatkowe">
    <fields>
      <edit name="Note" label="Uwagi" value="%[1]s"/>
      <edit name="Long" label="Opis" lines="2" value="%[2]s"/>
      <edit name="Short" label="Krótko" value="%[3]s"/>
    </fields>
  </group>
  <group><edit name="Bare" value="%[4]s" readonly="true"/></group>
</form>`
	long := "Klient prosi o dostawę przed 9:00, bo po 10:00 magazyn jest zamknięty, a kierowca nie ma klucza do rampy."
	draw := func(src string) string {
		form, err := Parse(strings.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		if msg := checkText(form, src); msg != "" {
			t.Error(msg)
		}
		return form.text(staticState{&Values{}, form}, TextOptions{Width: 50})
	}
	empty := draw(fmt.Sprintf(tmpl, "", "", "", "", "Empty"))
	full := draw(fmt.Sprintf(tmpl, long, long+"&#10;"+long, "tak", long, "Full"))
	shape := func(lines []string) []int {
		var out []int
		for _, l := range lines {
			out = append(out, cells(l))
		}
		return out
	}
	form0 := strings.Split(strings.TrimSuffix(empty, "\n"), "\n")
	if got := strings.Split(full, "\n")[:len(form0)]; !slices.Equal(shape(got), shape(form0)) {
		t.Errorf("long values changed the shape of the form:\n%s\nempty:\n%s", full, empty)
	}
	for _, want := range []string{
		"...[1]]", "...[2]", "...[3]", "[tak_", "[1] Zamówienie > Dodatkowe > Uwagi:",
		"[2] Zamówienie > Dodatkowe > Opis:", "rampy.\n    Klient prosi" /* przypis ma całą wartość, z podziałem wierszy */, "[3] Zamówienie > Bare:", `    "Klient prosi`, "rampy.\"",
	} {
		if !strings.Contains(full, want) {
			t.Errorf("no %q in\n%s", want, full)
		}
	}
	if strings.Contains(full, "[4]") || strings.Count(full, "[1] ") != 1 {
		t.Errorf("each value that does not fit gets exactly one note:\n%s", full)
	}
}

// Wiersz zwęża pola, zanim przeniesie którekolwiek niżej, jak flex na stronie.
// REQ: TXT-004
func TestTextRowShrinks(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="RowShrink"><row>
  <edit name="Code" label="Kod" width="narrow"/><edit name="City" label="Miasto" grow="true"/><edit name="Street" label="Ulica"/>
</row></form>`))
	if err != nil {
		t.Fatal(err)
	}
	for w, lines := range map[int]int{80: 1, 50: 1, 34: 2} {
		out := strings.TrimSuffix(form.text(staticState{&Values{}, form}, TextOptions{Width: w}), "\n")
		if got := len(strings.Split(out, "\n")); got != lines {
			t.Errorf("width %d: %d lines, want %d:\n%s", w, got, lines, out)
		}
	}
}

// Grupa wyłączona albo tylko do odczytu ma ramkę przerywaną i znacznik stanu po prawej; grupa w wyłączonej
// też jest wyłączona, a wyłączenie wygrywa z „tylko do odczytu”.
// REQ: TXT-005
func TestTextGroupState(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="GroupState">
  <group caption="Zwykła"><edit name="A" label="A"/></group>
  <group caption="Czytana" readonly="true"><edit name="B" label="B"/></group>
  <group caption="Zamknięta" enabled="false" readonly="true">
    <group caption="Wewnątrz"><edit name="C" label="C"/></group>
  </group>
</form>`))
	if err != nil {
		t.Fatal(err)
	}
	for uni, want := range map[bool][]string{
		false: {"+- Zwykła ---", "+. Czytana ...", "... [RO] .+", "+. Zamknięta ...", "+. Wewnątrz ...", "... [off] .+ :"},
		true:  {"┌─ Zwykła ───", "┌┄ Czytana ┄┄┄", "┄┄┄ [RO] ┄┐", "┌┄ Zamknięta ┄┄┄", "┆ ┌┄ Wewnątrz ┄┄┄", "┄ [off] ┄┐ ┆"},
	} {
		out := form.text(staticState{&Values{}, form}, TextOptions{Width: 60, Unicode: uni})
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("unicode=%v: no %q in\n%s", uni, w, out)
			}
		}
		if strings.Count(out, "[off]") != 2 || strings.Count(out, "[RO]") != 1 {
			t.Errorf("unicode=%v: wrong state tags:\n%s", uni, out)
		}
	}
}
