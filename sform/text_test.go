package sform

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// Gallery examples the text renderer draws in stage 1 (ADR 0035).
// REQ: TXT-001
// TestTextGolden draws every gallery example with the preview data (the ones /play/ shows), in two widths and
// both character sets, with a fixed moment instead of the clock.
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
// TestTextDrawsEveryElement: every element that may stand in the content or be a control draws itself as text.
func TestTextDrawsEveryElement(t *testing.T) {
	for kind, spec := range vocabulary {
		if (spec.flow || spec.control) && spec.drawText == nil && spec.drawTextInput == nil {
			t.Errorf("<%s> has no text drawing (drawText or drawTextInput)", kind)
		}
	}
}

// checkText checks the text of a form in several widths: no line is too wide, and in ASCII a non-ASCII character
// comes only from the form's text. checkForm calls it, so FuzzForm and random forms do too.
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
	rt, _ := Preview{Bools: Preview{}.Defaults(form)}.Run(form) // a form the program cannot build is drawn from the file only
	for _, w := range []int{0, 1, minTextWidth, 27 + len(xml)%60, 120, 61} {
		for _, uni := range []bool{false, true} {
			out := form.text(staticState{&Values{}, form}, TextOptions{Width: w, Unicode: uni})
			if rt != nil && w%2 == 1 { // a window with preview data, in some of the widths
				out = rt.text(TextOptions{Width: w, Unicode: uni})
			}
			if w == 61 && !uni {
				colored := form.text(staticState{&Values{}, form}, TextOptions{Width: w, Color: true})
				if sgr.ReplaceAllString(colored, "") != form.text(staticState{&Values{}, form}, TextOptions{Width: w}) {
					return "colours change the text:\n" + colored
				}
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
	// Long words, wide characters and combining characters in a field that barely fits.
	xml := `<form name="Wide" caption="Ｗｉｄｅ ｔｉｔｌｅ 文字文字文字文字文字文字文字文字文字文字文字文字文字文字">
    <group caption="Bardzo-długie-słowo-bez-spacji-które-trzeba-podzielić-na-kawałki">
      <group as="area" layout="horizontal">
        <edit name="A" caption="Ąę̃ śćź 漢字漢字漢字" value="漢字漢字漢字漢字漢字漢字漢字漢字漢字漢字漢字漢字漢字"/>
        <edit name="B" caption="B" lines="3" value="a&#10;b&#10;c&#10;d&#10;e"/>
        <number name="C" caption="C" unit="漢字漢字漢字漢字漢字漢字" value="12"/>
      </group>
    </group>
    <group caption="Druga"><note>krótko</note></group>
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
    <group caption="Lewa"><edit name="A" caption="Nazwa"/></group>
    <group caption="Prawa"><edit name="B" caption="Opis"/></group>
</form>`))
	if err != nil {
		t.Fatal(err)
	}
	draw := func(w int) []string {
		return strings.Split(form.text(staticState{&Values{}, form}, TextOptions{Width: w}), "\n")
	}
	// Two columns of at least 18rem (36 characters) each and a gap: 74 characters.
	if wide := draw(74); !strings.Contains(wide[0], "Lewa") || !strings.Contains(wide[0], "Prawa") {
		t.Errorf("at 74 characters the groups should stand side by side:\n%s", strings.Join(wide, "\n"))
	}
	narrow := draw(73)
	if strings.Contains(narrow[0], "Prawa") {
		t.Errorf("at 73 characters the groups should stand one under another:\n%s", strings.Join(narrow, "\n"))
	}
	// From 34rem (68 characters) the label stands beside the field, below that it goes above the field, as on a
	// narrow page.
	if !strings.Contains(narrow[1], "Nazwa") || !strings.Contains(narrow[1], "[") {
		t.Errorf("at 73 characters the label should stand next to the field:\n%s", strings.Join(narrow, "\n"))
	}
	if small := draw(60); strings.Contains(small[1], "[") || !strings.Contains(small[2], "[") {
		t.Errorf("at 60 characters the label should stand above the field:\n%s", strings.Join(small, "\n"))
	}
}

// The layout numbers from layout.go are the same numbers the style sheet uses.
// REQ: TXT-004
func TestLayoutMatchesStylesheet(t *testing.T) {
	css := Stylesheet()
	for _, want := range []string{
		fmt.Sprintf(".sf-hz > .sf-hz-item { flex: 1 1 %drem;", panelMinRem),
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
    <edit name="Read" caption="Czytaj" value="widać" readonly="true"/>
    <edit name="Off" caption="Wyłączone" value="blado" enabled="false"/>
    <edit name="Gone" caption="Ukryte" value="nie widać" visible="false"/>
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

// A value that does not fit does not change the shape of the form: the field ends with an ellipsis and a number,
// and the full text stands in a footnote under the form, with a path made of captions.
// REQ: TXT-006
func TestTextFootnotes(t *testing.T) {
	const tmpl = `<form name="Order%[5]s" caption="Zamówienie">
  <group caption="Dodatkowe">
      <edit name="Note" caption="Uwagi" value="%[1]s"/>
      <edit name="Long" caption="Opis" lines="2" value="%[2]s"/>
      <edit name="Short" caption="Krótko" value="%[3]s"/>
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
		"[2] Zamówienie > Dodatkowe > Opis:", "rampy.\n    Klient prosi" /* the footnote has the whole value, with line breaks */, "[3] Zamówienie > Bare:", `    "Klient prosi`, "rampy.\"",
	} {
		if !strings.Contains(full, want) {
			t.Errorf("no %q in\n%s", want, full)
		}
	}
	if strings.Contains(full, "[4]") || strings.Count(full, "[1] ") != 1 {
		t.Errorf("each value that does not fit gets exactly one note:\n%s", full)
	}
}

// A row narrows the fields before it moves any of them lower, like flex on a page.
// REQ: TXT-004
func TestTextRowShrinks(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="RowShrink"><row>
  <edit name="Code" caption="Kod" width="narrow"/><edit name="City" caption="Miasto" width="fill"/><edit name="Street" caption="Ulica"/>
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

// A disabled or read-only group has a dashed frame and a state mark on the right; a group inside a disabled one is
// disabled too, and disabled wins over „tylko do odczytu” ("read-only").
// REQ: TXT-005
func TestTextGroupState(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="GroupState">
  <group caption="Zwykła"><edit name="A" caption="A"/></group>
  <group caption="Czytana" readonly="true"><edit name="B" caption="B"/></group>
  <group caption="Zamknięta" enabled="false" readonly="true">
    <group caption="Wewnątrz"><edit name="C" caption="C"/></group>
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

// REQ: TXT-008
// TestTextColor: ANSI colours highlight the title, captions, errors and disabled controls, but do not change the
// layout: the text without codes is the same as without colours, and every line with a code returns to normal
// type at its end.
func TestTextColor(t *testing.T) {
	type colorForm struct {
		Name Edit
		Off  Edit
		Save Button
	}
	form, err := Parse(strings.NewReader(`<form name="Colors" caption="Zamówienie">
  <group caption="Dane" enabled="false"><edit name="Off" caption="Wyłączone"/></group>
  <edit name="Name" caption="Nazwa"/>
  <buttons><button name="Save" caption="Zapisz" default="true"/></buttons>
</form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &colorForm{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	target.Name.Error = "Wpisz nazwę"
	for _, uni := range []bool{false, true} {
		plain := rt.text(TextOptions{Width: 60, Unicode: uni})
		colored := rt.text(TextOptions{Width: 60, Unicode: uni, Color: true})
		if got := sgr.ReplaceAllString(colored, ""); got != plain {
			t.Errorf("unicode=%v: colours change the text:\n%s\nwant\n%s", uni, got, plain)
		}
		for _, want := range []string{"\x1b[1mZamówienie\x1b[0m", "\x1b[1mDane\x1b[0m", "\x1b[2m[off]\x1b[0m", "\x1b[31m", "\x1b[1m" + map[bool]string{false: "[[ Zapisz ]]", true: "⟪ Zapisz ⟫"}[uni]} {
			if !strings.Contains(colored, want) {
				t.Errorf("unicode=%v: no %q in\n%s", uni, want, colored)
			}
		}
		for i, line := range strings.Split(colored, "\n") {
			if codes := sgr.FindAllString(line, -1); len(codes) > 0 && codes[len(codes)-1] != "\x1b[0m" {
				t.Errorf("unicode=%v: line %d leaves a colour on: %q", uni, i+1, line)
			}
		}
		if strings.ContainsFunc(plain, isStyle) || strings.Contains(plain, "\x1b") {
			t.Errorf("unicode=%v: the text without colours has style marks", uni)
		}
	}
}

var sgr = regexp.MustCompile("\x1b\\[[0-9;]*m")

// REQ: TXT-009
// TestRuntimeServesText: the window serves its text picture at the address text, in the width and character set
// from the address, without colours; only for this machine, like the page.
func TestRuntimeServesText(t *testing.T) {
	type textForm struct{ Name Edit }
	form, err := Parse(strings.NewReader(`<form name="Served" caption="Okno"><edit name="Name" caption="Nazwa"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	target := &textForm{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	target.Name.Value = "Kowalski"
	get := func(url string) (int, string) {
		rec := httptest.NewRecorder()
		rt.Handler().ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
		return rec.Code, rec.Body.String()
	}
	code, body := get("http://127.0.0.1/text?width=40&unicode=1")
	if want := rt.text(TextOptions{Width: 40, Unicode: true}); code != 200 || body != want || !strings.Contains(body, "Kowalski") {
		t.Errorf("text: %d\n%s\nwant\n%s", code, body, want)
	}
	if _, body := get("http://127.0.0.1/text?width=99999"); strings.Contains(body, "\x1b") || len(strings.SplitN(body, "\n", 2)[0]) > maxTextWidth {
		t.Errorf("a width from the address is not capped, or the text has colours:\n%.200s", body)
	}
	if code, _ := get("http://example.com/text"); code != 403 {
		t.Errorf("text served to another machine: %d", code)
	}
	var b strings.Builder
	if err := rt.Text(&b, TextOptions{Width: 40, Unicode: true}); err != nil || b.String() != body {
		t.Errorf("Runtime.Text differs from the served text")
	}
}
