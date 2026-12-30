package sform

import (
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const previewXML = `<form name="AllForm" oncreate="FormCreate">
  <edit name="Nick" caption="{Caption}" readonly="{Locked}"/>
  <choice name="Kind" caption="k" source="Kinds"/>
  <lookup name="Buyer" caption="b"><column field="Name"/><column field="City"/></lookup>
  <files name="Scans" caption="s" visible="{Shown}"/>
  <progress name="Work"/>
  <tree name="Units"><column field="Title"/></tree>
  <tree name="Bare"/>
  <calendar name="Plan" ondayopen="DayOpen"><column field="Title"/></calendar>
  <grid name="Any" sortable="true" pagesize="3"/>
  <grid name="Items" editable="true" insertable="true" deletable="true" editing="always" ondelete="ItemDelete" onchange="ItemChange">
    <column field="Product" caption="Towar" type="lookup" source="FindProducts"><column field="Code"/><column field="Name"/></column>
    <column field="Count" caption="Ile" type="number" summary="sum"/>
    <column field="Unit" caption="J.m." type="choice"><item value="szt."/><item value="kg"/></column>
    <column field="Value" caption="Razem" summary="sum"/>
  </grid>
  <button name="Save" caption="Zapisz" onclick="SaveClick"/>
</form>`

func startPreview(t *testing.T, p Preview, xml string) *liveClient {
	t.Helper()
	form, err := Parse(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	rt, err := p.Run(form)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	t.Cleanup(srv.Close)
	c := &liveClient{t: t, srv: srv}
	c.token = tokenRe.FindStringSubmatch(c.get("/"))[1]
	return c
}

// REQ: RUN-011
func TestPreviewWorksWithoutAProgram(t *testing.T) {
	var calls []string
	c := startPreview(t, Preview{Called: func(event, procedure string, row int) {
		calls = append(calls, fmt.Sprintf("%s %s %d", event, procedure, row))
	}}, previewXML)
	page := c.get("/")
	for _, want := range []string{"Caption", "Kinds 2", "sample.txt", "40 / 100", "Title 3", "Name 1", `value="Code 1"`, `data-sf-entry="1"`, "szt."} {
		if !strings.Contains(page, want) {
			t.Errorf("the preview lacks %s", want)
		}
	}
	if strings.Contains(page, `name="Nick" data-sf-value="Nick" readonly`) {
		t.Error("a {Locked} control should start unlocked")
	}
	c.tell("Units", "toggle:0")
	c.tell("Plan", "dayopen:2026-03-10")
	c.tell("Any", "sort:Name")
	c.tell("Items", "look-find:0.Product:code 7")
	if page = c.get("/"); !strings.Contains(page, "Name 7") {
		t.Error("a lookup in a cell found nothing")
	}
	c.tell("Items", "look-pick:0.Product:0")
	c.tell("Items", "delete:1")
	c.tell("Items", "insert:")
	c.tell("Buyer", "find:city 12")
	c.tell("Buyer", "pick:0")
	if page = c.get("/"); !strings.Contains(page, `value="Code 7"`) || strings.Contains(page, `value="Code 2"`) || !strings.Contains(page, `value="Name 12"`) {
		t.Error("choosing records or deleting a row did not work")
	}
	want := []string{"oncreate FormCreate -1", "ondayopen DayOpen -1", "onchange ItemChange 0", "ondelete ItemDelete 1"}
	if !slices.Equal(calls, want) {
		t.Errorf("calls %q, want %q", calls, want)
	}

	locked := startPreview(t, Preview{Bools: map[string]bool{"Locked": true, "Shown": false}, Texts: map[string]string{"Caption": "Pseudonim"}}, previewXML)
	if page = locked.get("/"); !strings.Contains(page, "Pseudonim") || !strings.Contains(page, "readonly") || strings.Contains(page, `data-sf-unfile="Scans" hidden`) {
		t.Error("values from the caller are ignored")
	}
}

type focusTarget struct {
	First, Second Edit
	Go            Button
}

func (f *focusTarget) GoClick() {
	f.First.SetFocus()
	f.Second.SetFocus()
}

// REQ: RUN-010
func TestFocus(t *testing.T) {
	const xml = `<form name="F" focus="First"><edit name="First" caption="a"/><edit name="Second" caption="b"/><button name="Go" caption="c" onclick="GoClick"/></form>`
	form, err := Parse(strings.NewReader(xml))
	if err != nil {
		t.Fatal(err)
	}
	target := &focusTarget{}
	rt, err := Bind(form, target)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(rt.Handler())
	defer srv.Close()
	c := &liveClient{t: t, srv: srv}
	page := c.get("/")
	if !strings.Contains(page, ` data-sf-focus="First"`) {
		t.Error("the page does not say where the cursor starts")
	}
	c.token = tokenRe.FindStringSubmatch(page)[1]
	if resp := c.send("click", "Go", nil); resp.Focus != "Second" {
		t.Errorf("focus %q, want the last one asked for", resp.Focus)
	}
	if resp := c.send("click", "Nope", nil); resp.Focus != "" {
		t.Errorf("an old request came back: %q", resp.Focus)
	}
	// A request from before the page was shown (e.g. from oncreate) wins over the file, but only once.
	target.Second.SetFocus()
	if !strings.Contains(c.get("/"), ` data-sf-focus="Second"`) || !strings.Contains(c.get("/"), ` data-sf-focus="First"`) {
		t.Error("SetFocus before the page is shown")
	}
	for _, bad := range []string{"Nope", "Box", "Text"} {
		_, err := Parse(strings.NewReader(`<form name="F" focus="` + bad + `"><group name="Box"><note name="Text">x</note></group></form>`))
		if err == nil || !strings.Contains(err.Error(), "focus=") {
			t.Errorf("focus=%s: %v", bad, err)
		}
	}
}

// REQ: RUN-011
func TestVocabulary(t *testing.T) {
	seen := map[string]bool{}
	for _, e := range Vocabulary() {
		seen[e.Name] = true
		for _, at := range e.Attributes {
			if at.Type == "" || (at.Type == "enum" || at.Type == "names") != (len(at.Values) > 0) {
				t.Errorf("<%s %s>: type %q, values %v", e.Name, at.Name, at.Type, at.Values)
			}
		}
	}
	if len(seen) != len(vocabulary) {
		t.Errorf("%d elements, want %d", len(seen), len(vocabulary))
	}
}
