package sform

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"slices"
	"testing"
)

// REQ: FMT-006
func TestSchemaIsCurrent(t *testing.T) {
	var b bytes.Buffer
	if err := Schema(&b); err != nil {
		t.Fatal(err)
	}
	d := xml.NewDecoder(bytes.NewReader(b.Bytes()))
	for {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("the schema is not well-formed XML: %v", err)
		}
	}
	const path = "../schema/sform.xsd"
	if *update {
		if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if have, err := os.ReadFile(path); err != nil || !bytes.Equal(have, b.Bytes()) {
		t.Errorf("%s is not what sform schema writes now; run go test ./sform -run TestSchemaIsCurrent -update (%v)", path, err)
	}
}

// REQ: FMT-006
func TestSchemaLocationOnTheRootOnly(t *testing.T) {
	head := `<form name="F" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="../schema/sform.xsd">`
	if _, err := Parse(bytes.NewReader([]byte(head + `</form>`))); err != nil {
		t.Errorf("the root may point to the schema: %v", err)
	}
	inner := `<form name="F" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><fields><edit name="A" xsi:noNamespaceSchemaLocation="x.xsd"/></fields></form>`
	if _, err := Parse(bytes.NewReader([]byte(inner))); err == nil {
		t.Error("only the root may carry the schema location")
	}
}

// REQ: API-007
func TestVocabularyDescribesEvents(t *testing.T) {
	byName := map[string]ElementInfo{}
	for _, e := range Vocabulary() {
		byName[e.Name] = e
	}
	if !byName["form"].Root || byName["button"].Root {
		t.Error("only <form> starts a file")
	}
	b := byName["button"]
	if !b.Clickable || !slices.Contains(b.Events, EventInfo{Attr: "onclick", Name: "click"}) {
		t.Errorf("a button is clicked and raises click: %+v", b.Events)
	}
	tbl := byName["table"]
	if !tbl.RowScope || !slices.Contains(tbl.Events, EventInfo{Attr: "onselect", Name: "select", Row: true}) ||
		!slices.Contains(tbl.Events, EventInfo{Attr: "oncancel", Name: "cancel"}) {
		t.Errorf("table events and their row numbers: %+v", tbl.Events)
	}
	if !byName["note"].Text || !byName["edit"].Control {
		t.Error("a note holds text, an edit field has a value")
	}
	for _, a := range byName["column"].Attributes {
		if a.Name == "decimals" && !slices.Equal(a.When, []string{"type=number"}) {
			t.Errorf("decimals on a column needs type=number: %v", a.When)
		}
		if a.Name == "field" && len(a.When) != 0 {
			t.Error("field is allowed on every column")
		}
	}
}
