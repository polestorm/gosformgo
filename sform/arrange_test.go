package sform

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"
)

func layoutHTML(t *testing.T, src string, v *Values) string {
	t.Helper()
	form, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := form.HTML(&b, v); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// Each layout mode gives its own page shape; fixed and captions pass down (ADR 0046).
// REQ: FMT-008
func TestLayoutModes(t *testing.T) {
	two := `<group caption="A"><edit name="X" caption="X"/></group><group caption="B"><edit name="Y" caption="Y"/></group>`
	for _, tc := range []struct {
		name, src string
		want, not []string
	}{
		{"auto: pola w kolumnie tytułów, grupy obok siebie",
			`<form name="F"><edit name="Top" caption="T"/>` + two + `</form>`,
			[]string{`<div class="sf-fields">`, `<div class="sf-hz">`, `<div class="sf-hz-item"><fieldset`}, nil},
		{"vertical: grupy pod sobą",
			`<form name="F" layout="vertical">` + two + `</form>`,
			[]string{`class="sf-group"`}, []string{`sf-hz`}},
		{"horizontal: pola obok siebie, każde z tytułem w swojej komórce; width=\"fill\" bierze resztę",
			`<form name="F" layout="horizontal"><edit name="X" caption="X" width="fill"/><date name="D" caption="D"/></form>`,
			[]string{`<div class="sf-hz sf-hz-fill">`, `<div class="sf-hz-item sf-fill"><div data-sf-node="X" class="sf-cell sf-fill">`}, []string{`sf-fields`}},
		{"tabbed: karta z grupy traci ramkę, kartą może być pojedyncza kontrolka",
			`<form name="F"><group name="T" as="area" layout="tabbed"><group caption="Dane"><edit name="X" caption="X"/></group><edit name="N" caption="Uwagi" lines="3"/></group></form>`,
			[]string{`data-sf-tabs="T"`, `>Dane</label>`, `>Uwagi</label>`, `class="sf-tab-radio" name="sf-F-T" id="sf-F-T-0" checked>`},
			[]string{`<fieldset`, `<legend>`}},
		{"fixed przechodzi w dół: kolumna tytułów, rząd i podział",
			`<form name="F" fixed="true"><edit name="W" caption="W"/>` + two + `<split><edit name="L" caption="L"/><edit name="R" caption="R"/></split></form>`,
			[]string{`<div class="sf-fields sf-fixed">`, `<div class="sf-hz sf-fixed">`, `class="sf-split sf-fixed"`}, nil},
		{"captions: domyślnie pole wielowierszowe ma tytuł nad sobą, atrybut zmienia oba rodzaje",
			`<form name="F"><edit name="A" caption="A" lines="3"/><edit name="B" caption="B"/><group as="area" captions="above"><edit name="C" caption="C"/></group></form>`,
			[]string{`data-sf-node="A" class="sf-field sf-above"`, `data-sf-node="B" class="sf-field"><label class="sf-label"`, `data-sf-node="C" class="sf-field sf-above"`}, nil},
		{"area: bez ramki, tytuł nazywa obszar",
			`<form name="F"><group name="G" as="area" caption="Szukaj"><edit name="Q" caption="Q"/></group></form>`,
			[]string{`<div data-sf-vis="G" class="sf-area" data-sf-node="G" role="group" aria-labelledby="sf-F-G-caption">`, `<div class="sf-area-caption" id="sf-F-G-caption">Szukaj</div>`}, []string{`<fieldset`}},
		{"row: jedno pole z kilku kontrolek, tytuł w kolumnie tytułów",
			`<form name="F"><edit name="S" caption="Ulica"/><row caption="Miasto"><edit name="Z" width="narrow"/><edit name="C" width="fill"/></row></form>`,
			[]string{`<div data-sf-vis="_2" class="sf-field"><span class="sf-label" id="sf-F-_2-label">Miasto</span>`}, nil},
		{"bez tytułów: odcinek bez kolumny tytułów i bez pustych komórek (pkt 12)",
			`<form name="F"><edit name="S" placeholder="Szukaj"/><row><check name="A" caption="A"/><check name="B" caption="B"/></row></form>`,
			[]string{`<div class="sf-fields sf-untitled">`, `<div data-sf-node="S" class="sf-field"><div class="sf-control">`, `class="sf-field"><div class="sf-row" data-sf-node="_2" role="group">`},
			[]string{`<span class="sf-label">`, `id="sf-F-_2-label"`}},
		{"mieszany: pole bez tytułu wśród pól z tytułami stoi w kolumnie kontrolek",
			`<form name="F"><edit name="S" placeholder="Szukaj"/><edit name="N" caption="Nazwa"/></form>`,
			[]string{`<div class="sf-fields">`, `<div data-sf-node="S" class="sf-field"><span class="sf-label"></span>`}, []string{`sf-untitled`}},
		{"tytuł zmienny liczy się jako tytuł, także pusty: układ nie skacze",
			`<form name="F"><edit name="S" caption="{Title}"/><edit name="T" var="caption"/></form>`,
			[]string{`<div class="sf-fields">`}, []string{`sf-untitled`}},
		{"tytuł nad polem i podpis pola wyboru nie potrzebują kolumny",
			`<form name="F"><edit name="M" caption="Uwagi" lines="3"/><check name="C" caption="Zgoda"/></form>`,
			[]string{`<div class="sf-fields sf-untitled">`}, nil},
	} {
		got := layoutHTML(t, tc.src, nil)
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: missing %q in\n%s", tc.name, w, got)
			}
		}
		for _, n := range tc.not {
			if strings.Contains(got, n) {
				t.Errorf("%s: unexpected %q in\n%s", tc.name, n, got)
			}
		}
	}
}

// Layout in braces: the program switches the same container between tabs and one long page.
// REQ: FMT-008
func TestLayoutFromTheProgram(t *testing.T) {
	src := `<form name="F"><group name="G" as="area" layout="{Mode}"><group caption="A"><edit name="X" caption="X"/></group><group caption="B"><edit name="Y" caption="Y"/></group></group></form>`
	if got := layoutHTML(t, src, &Values{Texts: map[string]string{"Mode": "tabbed"}}); !strings.Contains(got, `data-sf-tabs="G"`) {
		t.Errorf("layout {Mode}=tabbed: no tabs in\n%s", got)
	}
	if got := layoutHTML(t, src, &Values{Texts: map[string]string{"Mode": "vertical"}}); strings.Contains(got, `sf-tab`) || strings.Contains(got, `sf-hz`) {
		t.Errorf("layout {Mode}=vertical: tabs or a row in\n%s", got)
	}
}

// Old containers and the label attribute are gone; a collapsible group cannot be tabs.
// REQ: FMT-008
func TestLayoutErrors(t *testing.T) {
	for src, code := range map[string]string{
		`<fields><edit name="A"/></fields>`:                       CodeUnknownElement,
		`<panels><group caption="A"/></panels>`:                   CodeUnknownElement,
		`<tabs><tab caption="A"/></tabs>`:                         CodeUnknownElement,
		`<edit name="A" label="A"/>`:                              CodeUnknownAttribute,
		`<group caption="A" layout="columns"/>`:                   CodeBadValue,
		`<group caption="A" as="box"/>`:                           CodeBadValue,
		`<group caption="A" collapsible="true" layout="tabbed"/>`: CodeConflict,
		`<edit name="A" layout="vertical"/>`:                      CodeUnknownAttribute,
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + src + `</form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: error %v, want %s", src, err, code)
		}
	}
}

// REQ: FMT-010
func TestFullWidthForm(t *testing.T) {
	for width, class := range map[string]string{"full": `class="sf-form sf-full"`, "wide": `class="sf-form sf-wide"`, "": `class="sf-form"`} {
		src := `<form name="F"`
		if width != "" {
			src += ` width="` + width + `"`
		}
		form, err := Parse(strings.NewReader(src + `><edit name="A"/></form>`))
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		if err := form.HTML(&b, &Values{}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(b.String(), class+" ") {
			t.Errorf("width=%q: no %s in %s", width, class, b.String())
		}
	}
	for _, rule := range []string{".sf-form.sf-full { max-width: none;", ".sf-form.sf-full .sf-fields { max-width: 42rem; }"} {
		if !strings.Contains(stylesheet, rule) {
			t.Errorf("the style sheet lacks %q", rule)
		}
	}
}

// REQ: HTML-006
func TestSteadyScrollbars(t *testing.T) {
	css := Stylesheet()
	for _, want := range []string{"::-webkit-scrollbar", `[data-sf-scrollbars="system"]`, "animation-timeline: scroll(nearest block)", ".sf-wizard-body"} {
		if !strings.Contains(css, want) {
			t.Errorf("the style sheet lacks %s", want)
		}
	}
	// Standard scrollbar properties in Chrome turn off ::-webkit-scrollbar, so the style sheet does not use them.
	for _, banned := range []string{"scrollbar-color:", "scrollbar-width:"} {
		if strings.Contains(css, banned) {
			t.Errorf("the style sheet sets %s, which brings back overlay scroll bars in Chrome", banned)
		}
	}
	for _, system := range []bool{false, true} {
		form, _ := Parse(strings.NewReader(`<form name="F"><edit name="A"/></form>`))
		type target struct{ A Edit }
		app := NewApp("pl")
		app.SystemScrollbars = system
		rt, err := app.Add(form, &target{})
		if err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(rt.Handler())
		page := (&liveClient{t: t, srv: srv}).get("/")
		srv.Close()
		if strings.Contains(page, `data-sf-scrollbars="system"`) != system {
			t.Errorf("SystemScrollbars %v: the page says %v", system, !system)
		}
	}
}
