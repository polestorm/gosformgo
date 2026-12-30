package sform

import (
	"net/http/httptest"
	"strings"
	"testing"
)

const sliderForm = `<form name="SliderForm">
  <number name="Humidity" caption="Wilgotność" as="slider" min="0" max="100" step="2.5" unit="%" ticks="25" onchange="Moved"/>
  <choice name="Risk" caption="Ryzyko" as="slider" required="true">
    <item value="low" caption="Małe"/>
    <item value="high" caption="Duże"/>
  </choice>
  <choice name="Free" caption="Od programu" as="slider" source="Items"/>
  <button name="Save" caption="Zapisz" default="true" onclick="SaveClick"/>
</form>`

type sliderTarget struct {
	Humidity     Number
	Risk, Free   Choice
	Save         Button
	items        []Item
	moved, saved int
}

func (f *sliderTarget) Moved()        { f.moved++ }
func (f *sliderTarget) SaveClick()    { f.saved++ }
func (f *sliderTarget) Items() []Item { return f.items }

func bindLive(t *testing.T, source string, target any) *liveClient {
	t.Helper()
	form, err := Parse(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c
}

// An untouched slider has no value: the program sees an empty number and an empty choice, and required stops the
// save.
// REQ: CTL-033
func TestSlider(t *testing.T) {
	f := &sliderTarget{items: []Item{{Value: "1", Caption: "Jeden"}, {Value: "2", Caption: "Dwa"}, {Value: "3", Caption: "Trzy"}}}
	c := bindLive(t, sliderForm, f)
	page := c.get("/")
	for _, want := range []string{`type="range" class="sf-range" data-sf-text="" min="0" max="100" step="2.5" value="0" aria-valuetext="nie wybrano"`,
		`data-sf-stop="low">Małe</span>`, `sf-slider-n3`, `>75</text>`, `x="25.00%"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if strings.Contains(page, "style=") {
		t.Error("the page has an inline style, which its policy forbids")
	}
	empty := map[string]any{"Humidity": "", "Risk": "", "Free": ""}
	c.send("click", "Save", empty)
	if !f.Humidity.Empty || f.saved != 0 || f.Risk.Error == "" {
		t.Errorf("untouched: empty %v, saved %d, error %q", f.Humidity.Empty, f.saved, f.Risk.Error)
	}
	c.send("change", "Humidity", map[string]any{"Humidity": "62,5", "Risk": "high", "Free": "9"})
	if f.Humidity.Value.String() != "62.5" || f.moved != 1 || f.Risk.Value != "high" || f.Free.Value != "" {
		t.Errorf("moved: %v, %d, %q, %q", f.Humidity.Value, f.moved, f.Risk.Value, f.Free.Value)
	}
	if page = c.get("/"); !strings.Contains(page, `value="62.5" aria-valuetext="62,5 %"`) || !strings.Contains(page, `sf-slider-on" data-sf-stop="high"`) {
		t.Error("the chosen values are not shown")
	}
	c.send("click", "Save", map[string]any{"Humidity": "62,5", "Risk": "high", "Free": ""})
	if f.saved != 1 {
		t.Error("a complete form was not saved")
	}
	// Items that cannot be placed on a scale are given by an ordinary list.
	f.items = f.items[:1]
	if page = c.get("/"); !strings.Contains(page, "<select") {
		t.Error("one item should be shown as a list")
	}
}

func TestSliderInTheFile(t *testing.T) {
	for source, code := range map[string]string{
		`<number name="A" as="slider" max="5"/>`:                                                   CodeMissingAttribute,
		`<number name="A" as="slider" min="5" max="5"/>`:                                           CodeBadValue,
		`<number name="A" as="slider" min="0" max="5" ticks="0"/>`:                                 CodeBadValue,
		`<number name="A" as="slider" min="0" max="1000000" ticks="1"/>`:                           CodeBadValue,
		`<number name="A" ticks="1"/>`:                                                             CodeConflict,
		`<number name="A" vertical="true"/>`:                                                       CodeConflict,
		`<choice name="A" as="slider"><item value="a"/></choice>`:                                  CodeConflict,
		`<choice name="A" as="slider"><item value="a"/><item value="b" enabled="false"/></choice>`: CodeConflict,
		`<choice name="A" as="radio" vertical="true"><item value="a"/></choice>`:                   CodeConflict,
		`<grid name="A"><column field="B" type="number" as="slider"/></grid>`:                      CodeBadValue,
		`<stages name="A"><item value="a"/><item value="a"/></stages>`:                             CodeConflict,
		`<stages name="A" value="b"><item value="a"/></stages>`:                                    CodeBadValue,
		`<stages name="A" tone="red"><item value="a"/></stages>`:                                   CodeBadValue,
		`<stages name="A"/>`: CodeMissingAttribute,
	} {
		_, err := Parse(strings.NewReader(`<form name="F">` + source + `</form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: %v, want %s", source, err, code)
		}
	}
}

// Bounds from the program may be wrong or give too many ticks; the slider then has to not work, not hang the
// program.
func TestSliderLimitsFromProgram(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><number name="A" as="slider" min="0" max="{Top}" ticks="1"/></form>`))
	if err != nil {
		t.Fatal(err)
	}
	for top, want := range map[string]string{"0": " disabled", "x": " disabled", "9000000000000000000": `max="9000000000000000000"`, "4": "</svg>"} {
		var out strings.Builder
		if err := form.HTML(&out, &Values{Texts: map[string]string{"Top": top}}); err != nil || !strings.Contains(out.String(), want) {
			t.Errorf("max=%s: no %s", top, want)
		}
	}
}

type stagesTarget struct {
	Stage Stages
	tone  string
	skip  bool
}

func (f *stagesTarget) Tone() string { return f.tone }
func (f *stagesTarget) Steps() []Item {
	return []Item{{Value: "a", Caption: "Zgłoszona", Hint: "12.12"}, {Value: "b", Caption: "Badana", Disabled: f.skip}, {Value: "c", Caption: "Zamknięta"}}
}

// REQ: CTL-034
func TestStages(t *testing.T) {
	f := &stagesTarget{tone: "danger", skip: true}
	c := bindLive(t, `<form name="F"><stages name="Stage" source="Steps" tone="{Tone}"/></form>`, f)
	if page := c.get("/"); strings.Contains(page, "aria-current") || strings.Contains(page, "sf-stage-done") || !strings.Contains(page, `aria-label="Etapy"`) {
		t.Error("nothing has started, yet a stage is marked")
	}
	f.Stage.Value = "c"
	page := c.get("/")
	for _, want := range []string{`sf-stage-done sf-stage-past"><span class="sf-stage-name">Zgłoszona</span>`, `<span class="sf-hidden-text"> (zakończony)</span>`,
		`<span class="sf-stage-hint">12.12</span>`, `sf-stage-skipped sf-stage-past`, `(pominięty)`, `sf-stage-now sf-tone-danger" aria-current="step"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	// The page does not change the stage: it is not a field.
	c.send("change", "Stage", map[string]any{"Stage": "a"})
	if f.Stage.Value != "c" {
		t.Error("the page changed the stage")
	}
}
