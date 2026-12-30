package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/polestorm/gosformgo/sform"
)

// Every sample can run without a program, and the gallery shows every element of the format.
// REQ: DATA-004
func TestEverySampleRuns(t *testing.T) {
	for _, s := range append(append(append([]playSample{}, gallerySamples...), demoSamples...), trialSamples...) {
		if resp, run := playRender(playRequest{XML: string(s.text)}); run == nil {
			t.Errorf("%s: %+v", s.name, resp.Problems)
		}
		if s.file != "" && s.data == nil {
			t.Errorf("%s: the gallery sample has no data file (ADR 0061)", s.file)
		}
		if resp, run := playRender(playRequest{XML: string(s.text), Data: string(s.data)}); s.data != nil && run == nil {
			t.Errorf("%s with its data: %+v", s.name, resp.Problems)
		}
	}
	shown := map[string]bool{}
	var walk func(n *sform.Node)
	walk = func(n *sform.Node) {
		shown[n.Kind] = true
		if icon, ok := n.Attr("icon"); ok {
			shown["icon "+icon.Raw] = true
		}
		for _, ch := range n.Children {
			walk(ch)
		}
	}
	for _, s := range gallerySamples {
		walk(parse(s.text).Root)
	}
	for _, name := range sform.IconNames() {
		if !shown["icon "+name] {
			t.Errorf("no sample in the gallery shows the icon %s", name)
		}
	}
	for _, e := range sform.Vocabulary() {
		if !shown[e.Name] {
			t.Errorf("no sample in the gallery shows <%s>", e.Name)
		}
	}
}

func TestPlayServer(t *testing.T) {
	srv := httptest.NewServer(playHandler("coffee"))
	defer srv.Close()
	do := func(method, path, body string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(data)
	}
	if _, page := do("GET", "/play/", ""); !strings.Contains(page, `<option value="coffee" selected>`) || !strings.Contains(page, "Plan miesiąca</button>") {
		t.Error("the page lacks the themes or the list of controls")
	}
	if _, text := do("GET", "/play/sample/0", ""); !strings.Contains(text, "OverviewForm") {
		t.Error("the first sample is not the overview")
	}
	render := func() string {
		_, resp := do("POST", "/play/render", `{"xml":"<form name=\"F\" oncreate=\"Start\"><edit name=\"A\" caption=\"a\" visible=\"{Show}\"/></form>"}`)
		return resp
	}
	if resp := render(); !strings.Contains(resp, `"run":1`) || !strings.Contains(resp, `{"name":"Show","type":"bool","on":true}`) {
		t.Errorf("render: %s", resp)
	}
	if code, page := do("GET", "/play/run/1/", ""); code != 200 || !strings.Contains(page, `data-sf-node="A"`) {
		t.Errorf("the running form: %d", code)
	}
	if code, text := do("GET", "/play/run/1/text?width=30&unicode=1", ""); code != 200 || !strings.Contains(text, "a\n▕") {
		t.Errorf("the running form as text: %d\n%s", code, text)
	}
	if _, page := do("GET", "/play/", ""); !strings.Contains(page, `<option value="unicode">`) {
		t.Error("the page has no text view")
	}
	if _, css := do("GET", "/play/run/1/sform.css", ""); !strings.Contains(css, `[data-sf-theme="rainy-day"]`) {
		t.Error("the running form has no themes")
	}
	if _, calls := do("GET", "/play/run/1/calls", ""); !strings.Contains(calls, "oncreate: Start()") {
		t.Errorf("calls: %s", calls)
	}
	const file = "<form name=\"F\">\n  <!-- a\n  b -->\n  <edit name=\"A"
	_, colored := do("POST", "/play/color", file)
	if !strings.Contains(colored, `<span class="hl-tag">&lt;form</span>`) || strings.Count(colored, "\n") != strings.Count(file, "\n") {
		t.Errorf("colours: %s", colored)
	}
	if _, css := do("GET", "/play/colors.css", ""); strings.Count(css, ".hl-tag") != 4 {
		t.Error("the colours should cover the system setting, light and dark")
	}
	for range playKept {
		render()
	}
	if code, _ := do("GET", "/play/run/1/", ""); code != 404 {
		t.Errorf("an old run is still there: %d", code)
	}
	// A file error comes back with the line and the code, without a running form.
	if _, resp := do("POST", "/play/render", `{"xml":"<form name=\"F\">\n<bogus/>\n</form>"}`); !strings.Contains(resp, `"run":0`) || !strings.Contains(resp, fmt.Sprintf(`"line":%d`, 2)) {
		t.Errorf("a broken file: %s", resp)
	}
}

// An error in the data points to the data document and its line, not to the form.
func TestPlayDataProblems(t *testing.T) {
	form := `<form name="F"><edit name="Title"/></form>`
	resp, run := playRender(playRequest{XML: form, Data: "<data xmlns=\"urn:polestorm:sform:data\">\n<value name=\"Nothing\">x</value></data>"})
	if run != nil || len(resp.Problems) != 1 || resp.Problems[0].File != "data" || resp.Problems[0].Line != 2 {
		t.Errorf("got %+v", resp.Problems)
	}
	resp, run = playRender(playRequest{XML: form, Data: "<data/>"})
	if run != nil || len(resp.Problems) != 1 || resp.Problems[0].File != "data" {
		t.Errorf("got %+v", resp.Problems)
	}
}
