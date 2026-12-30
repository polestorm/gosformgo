package sform

import (
	"slices"
	"strings"
	"testing"
)

const inheritForm = `<form name="InheritForm" update="typing" var="enabled readonly visible">
  <group name="Production" caption="Produkcja" update="commit">
    <edit name="Batch"/>
    <edit name="Own" enabled="true" update="typing"/>
    <buttons><button name="Start" caption="Start" onclick="StartClick"/></buttons>
  </group>
  <group caption="Zatwierdzenie" enabled="{CanApprove}"><edit name="Approver"/></group>
  <row readonly="true"><edit name="Signed"/></row>
  <edit name="Free"/>
</form>`

type inheritTarget struct {
	Production                   Panel
	Batch, Own, Signed, Approver Edit
	Free                         Edit
	Start                        Button

	can, started bool
}

func (f *inheritTarget) CanApprove() bool { return f.can }
func (f *inheritTarget) StartClick()      { f.started = true }

// tagOf returns the tag of the field with the given id.
func tagOf(page, id string) string {
	i := strings.Index(page, `id="`+id+`"`)
	if i < 0 {
		return ""
	}
	start := strings.LastIndex(page[:i], "<")
	return page[start : i+strings.Index(page[i:], ">")]
}

// REQ: CTL-042
func TestInheritedState(t *testing.T) {
	p := newInstances(t, false)
	form, err := Parse(strings.NewReader(inheritForm))
	if err != nil {
		t.Fatal(err)
	}
	var target *inheritTarget
	if err := Register(p.app, form, func(*Create) (*inheritTarget, error) { target = &inheritTarget{}; return target, nil }); err != nil {
		t.Fatal(err)
	}
	c, path, page := p.open("/InheritForm/")
	for id, want := range map[string]bool{"Approver": true, "Batch": false, "Own": false, "Free": false} {
		if got := strings.Contains(tagOf(page, "sf-InheritForm-"+id), " disabled"); got != want {
			t.Errorf("%s disabled: %v", id, got)
		}
	}
	if !strings.Contains(tagOf(page, "sf-InheritForm-Signed"), " readonly") {
		t.Error("a field in a read-only row should be read-only")
	}
	// A closed container: the page will not change the field (K4).
	c.send("change", "Approver", map[string]any{"Approver": "x", "Signed": "x", "Free": "ok"})
	if target.Approver.Value != "" || target.Signed.Value != "" || target.Free.Value != "ok" {
		t.Errorf("a locked container let the page in: %+v", target)
	}
	// A value in braces opens the container while the program runs.
	target.can = true
	c, _, page = p.open(path)
	c.send("change", "Approver", map[string]any{"Approver": "Anna"})
	if target.Approver.Value != "Anna" || strings.Contains(tagOf(page, "sf-InheritForm-Approver"), " disabled") {
		t.Errorf("the open container should let the field in: %q", target.Approver.Value)
	}
	// The program closes the panel: the fields and the button in it are closed, although their own state does not change.
	target.Production.Enabled = false
	c, _, page = p.open(path)
	c.send("change", "Own", map[string]any{"Own": "x"})
	c.send("click", "Start", nil)
	if !strings.Contains(tagOf(page, "sf-InheritForm-Own"), " disabled") || !target.Own.Enabled || target.Own.Value != "" || target.started {
		t.Errorf("the panel closed by the program should lock what is in it: %+v", target)
	}
}

// REQ: CTL-042
func TestInheritedOptions(t *testing.T) {
	form, err := Parse(strings.NewReader(inheritForm))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	form.HTML(&b, nil)
	page := b.String()
	for id, want := range map[string]string{"Batch": "commit", "Own": "typing", "Free": "typing", "Signed": "typing"} {
		if !strings.Contains(tagOf(page, "sf-InheritForm-"+id), `data-update="`+want+`"`) {
			t.Errorf("%s: %s", id, tagOf(page, "sf-InheritForm-"+id))
		}
	}
	// A container accepts only inherited attributes, and an element that does not have them does not accept them at all.
	for xml, code := range map[string]string{
		`<form name="F"><row update="nonsense"><edit name="A"/></row></form>`:                                                        CodeBadValue,
		`<form name="F"><group onchange="X"><edit name="A"/></group></form>`:                                                         CodeUnknownAttribute,
		`<form name="F"><note update="typing">x</note></form>`:                                                                       CodeUnknownAttribute,
		`<form name="F"><group as="area" layout="tabbed" readonly="true"><group caption="A"><edit name="A"/></group></group></form>`: "",
	} {
		_, err := Parse(strings.NewReader(xml))
		var all Errors
		errorsAs := err != nil
		if errorsAs {
			all = err.(Errors)
		}
		if code == "" && err != nil || code != "" && !slices.ContainsFunc(all, func(e *Error) bool { return e.Code == code }) {
			t.Errorf("%s: %v", xml, err)
		}
	}
	for _, e := range Vocabulary() {
		if e.Name != "group" {
			continue
		}
		i := slices.IndexFunc(e.Attributes, func(a AttributeInfo) bool { return a.Name == "readonly" })
		if i < 0 || e.Attributes[i].Inherit != "lock" {
			t.Errorf("the vocabulary should show the inherited attributes of a container: %+v", e.Attributes)
		}
	}
}

// A read-only group: a file cannot be chosen or removed, also when the page sends it anyway; an ordinary
// button works, because it is an action, not a field value.
// REQ: CTL-042
func TestReadOnlyGroupKeepsFiles(t *testing.T) {
	p := newInstances(t, false)
	form, err := Parse(strings.NewReader(`<form name="LockedDocsForm">
  <group readonly="true">
    <file name="Doc"/>
    <files name="Att"/>
    <buttons><button name="Close" caption="Zamknij" onclick="CloseClick"/></buttons>
  </group>
</form>`))
	if err != nil {
		t.Fatal(err)
	}
	var target *lockedDocs
	if err := Register(p.app, form, func(*Create) (*lockedDocs, error) {
		target = &lockedDocs{}
		target.Att.Items = []Attachment{{Name: "umowa.pdf", Data: []byte("x")}}
		return target, nil
	}); err != nil {
		t.Fatal(err)
	}
	c, _, page := p.open("/LockedDocsForm/")
	if !strings.Contains(tagOf(page, "sf-LockedDocsForm-Doc"), " disabled") {
		t.Error("the file picker in a read-only group should be off")
	}
	c.upload("Doc", "skan.png", []byte("png"))
	c.upload("Att", "nowy.pdf", []byte("pdf"))
	c.tell("Att", "remove:0:umowa.pdf")
	c.send("click", "Close", nil)
	if target.Doc.Name != "" || len(target.Att.Items) != 1 || target.Att.Items[0].Name != "umowa.pdf" || !target.closed {
		t.Errorf("read-only files changed or the button did not work: %q %+v closed=%v", target.Doc.Name, target.Att.Items, target.closed)
	}
}

type lockedDocs struct {
	Doc    File
	Att    Files
	Close  Button
	closed bool
}

func (f *lockedDocs) CloseClick() { f.closed = true }
