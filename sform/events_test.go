package sform

import (
	"html"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// REQ: RUN-012
func TestSharedEventsInTheVocabulary(t *testing.T) {
	events := map[string][]string{}
	rows := map[string]bool{}
	for _, e := range Vocabulary() {
		for _, ev := range e.Events {
			events[e.Name] = append(events[e.Name], ev.Attr)
			rows[e.Name+"."+ev.Attr] = ev.Row
		}
	}
	for element, want := range map[string][]string{
		"edit":     {"onchange", "onclick", "onenter", "onexit", "onhover"},
		"button":   {"onclick", "onenter", "onexit", "onhover"},
		"group":    {"onenter", "onexit"}, // kontener: bez kliknięcia
		"tab":      {"onenter", "onexit"},
		"note":     {"onclick", "onhover"}, // bez kursora
		"menuitem": {"onclick"},            // tylko zdarzenia własne
		"tool":     {"onclick"},
		"form":     {"oncreate", "onshow"},
	} {
		if got := events[element]; !slices.Equal(got, want) {
			t.Errorf("%s: events %v, want %v", element, got, want)
		}
	}
	if !slices.Contains(events["grid"], "onenter") || rows["grid.onenter"] || rows["grid.onclick"] {
		t.Errorf("grid: shared events without a row number expected, got %v", events["grid"])
	}
	for _, src := range []string{
		`<group name="G" onclick="GClick"><fields><edit name="A" label="A"/></fields></group>`,
		`<grid name="T"><column field="A" type="edit" onenter="AEnter"/></grid>`, // nie w wierszu
		`<menu><menuitem name="M" caption="M" onhover="MHover"/></menu>`,
	} {
		if _, err := Parse(strings.NewReader(`<form name="F">` + src + `</form>`)); err == nil || !strings.Contains(err.Error(), CodeUnknownAttribute) {
			t.Errorf("%s: want %s, got %v", src, CodeUnknownAttribute, err)
		}
	}
}

const eventsForm = `<form name="EventsForm" events="by-name">
  <group name="Box" caption="Ramka" onexit="BoxExit">
    <fields>
      <edit name="Price" label="Cena" onchange="PriceChange" onenter="PriceEnter" onexit="PriceExit" onclick="PriceClick"/>
      <edit name="Code" label="Kod" enabled="false" var="enabled" onclick="CodeClick"/>
      <edit name="Plain" label="Zwykłe"/>
    </fields>
  </group>
  <note name="Info" onhover="InfoHover">Najedź tu</note>
  <buttons><button name="Go" caption="Dalej"/></buttons>
</form>`

type eventsTarget struct {
	Box                Panel
	Price, Code, Plain Edit
	Info               Note
	Go                 Button
	calls              []string
}

func (f *eventsTarget) BoxExit()     { f.calls = append(f.calls, "box exit") }
func (f *eventsTarget) PriceChange() { f.calls = append(f.calls, "price change "+f.Price.Value) }
func (f *eventsTarget) PriceEnter()  { f.calls = append(f.calls, "price enter") }
func (f *eventsTarget) PriceExit()   { f.calls = append(f.calls, "price exit "+f.Price.Value) }
func (f *eventsTarget) PriceClick()  { f.calls = append(f.calls, "price click") }
func (f *eventsTarget) CodeClick()   { f.calls = append(f.calls, "code click") }
func (f *eventsTarget) InfoHover()   { f.calls = append(f.calls, "info hover") }
func (f *eventsTarget) PlainEnter()  { f.calls = append(f.calls, "plain enter") } // events="by-name"
func (f *eventsTarget) GoClick()     { f.calls = append(f.calls, "go click") }

// REQ: RUN-012
func TestSharedEventsCallTheProgram(t *testing.T) {
	form, err := Parse(strings.NewReader(eventsForm))
	if err != nil {
		t.Fatal(err)
	}
	target := &eventsTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	if w := rt.Warnings(); len(w) != 0 {
		t.Errorf("a shared event the program does not have is no warning: %v", w)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	page := c.get("/")
	c.token = regexp.MustCompile(`data-token="([0-9a-f]+)"`).FindStringSubmatch(page)[1]
	on := regexp.MustCompile(`data-sf-on="([^"]*)"`).FindStringSubmatch(page)
	want := `{"Box":["exit"],"Code":["click"],"Info":["hover"],"Plain":["enter"],"Price":["click","enter","exit"]}`
	if on == nil || html.UnescapeString(on[1]) != want {
		t.Fatalf("the page lists what the program listens to: got %v, want %s", on, want)
	}

	values := map[string]any{"Price": "", "Code": "", "Plain": ""}
	step := func(kind, name string) {
		resp := c.send(kind, name, values)
		c.version = resp.Version
	}
	step("enter", "Price")
	step("click", "Price")
	values["Price"] = "12"
	step("exit", "Price") // wartość przyszła razem z wyjściem: najpierw zmiana, potem wyjście
	step("exit", "Box")
	step("click", "Code")  // wyłączone pole kliknięcia nie zgłasza
	step("hover", "Price") // program nie słucha
	step("hover", "Info")
	step("enter", "Plain")
	step("click", "Go")
	want = "price enter, price click, price change 12, price exit 12, box exit, info hover, plain enter, go click"
	if got := strings.Join(target.calls, ", "); got != want {
		t.Errorf("calls:\n got %s\nwant %s", got, want)
	}
}

type badEventsTarget struct{ eventsTarget }

func (f *badEventsTarget) PlainExit(int) {}

// REQ: RUN-012
func TestSharedEventByNameWithAWrongSignature(t *testing.T) {
	form, err := Parse(strings.NewReader(eventsForm))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Bind(form, &badEventsTarget{}); err == nil || !strings.Contains(err.Error(), "func PlainExit()") {
		t.Errorf("want a bind error for PlainExit(int), got %v", err)
	}
}

// REQ: RUN-012
func TestContractNamesTheContainer(t *testing.T) {
	form, err := Parse(strings.NewReader(eventsForm))
	if err != nil {
		t.Fatal(err)
	}
	parent := map[string]string{}
	for _, f := range form.Contract.Fields {
		parent[f.Name] = f.Parent
	}
	for name, want := range map[string]string{"Box": "", "Price": "Box", "Code": "Box", "Info": "", "Go": ""} {
		if parent[name] != want {
			t.Errorf("%s: parent %q, want %q", name, parent[name], want)
		}
	}
}
