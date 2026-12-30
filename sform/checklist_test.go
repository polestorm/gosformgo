package sform

import (
	"encoding/json"
	"strings"
	"testing"
)

const checklistForm = `<form name="AuditForm">
  <checklist name="Audit" caption="Audyt" source="Questions" required="true" readonly="{Closed}" onchange="Answered">
    <answer value="ok" caption="Zgodne" tone="success"/>
    <answer value="nc" caption="Niezgodne" tone="danger" comment="required"/>
  </checklist>
  <button name="Finish" caption="Zakończ" default="true" onclick="FinishClick"/>
</form>`

type auditTarget struct {
	Audit              Checklist
	Finish             Button
	closed             bool
	answered, finished int
}

func (f *auditTarget) Closed() bool { return f.closed }
func (f *auditTarget) Answered()    { f.answered++ }
func (f *auditTarget) FinishClick() { f.finished++ }
func (f *auditTarget) Questions() []Item {
	return []Item{{Value: "a", Caption: "Pierwsze?"}, {Value: "b", Caption: "Drugie?", Hint: "8.3"}, {Value: "c", Caption: "Trzecie?", Disabled: true}}
}

func audit(answers map[string][2]string) map[string]any {
	text, _ := json.Marshal(answers)
	return map[string]any{"Audit": string(text)}
}

// A missing answer and a missing required comment are pointed out only by the default button; after that the
// message is counted live. A skipped question needs no answer.
// REQ: CTL-035
func TestChecklist(t *testing.T) {
	f := &auditTarget{}
	c := bindLive(t, checklistForm, f)
	c.send("change", "Audit", audit(map[string][2]string{"a": {"nc", ""}}))
	if f.answered != 1 || f.Audit.Answers["a"].Value != "nc" || f.Audit.Error != "" {
		t.Errorf("first answer: %d, %v, %q", f.answered, f.Audit.Answers, f.Audit.Error)
	}
	kept := f.Audit.Answers
	c.send("click", "Finish", audit(map[string][2]string{"a": {"nc", " "}}))
	if want := "Pytania bez odpowiedzi: 1. Odpowiedzi, które wymagają komentarza: 1."; f.finished != 0 || f.Audit.Error != want {
		t.Errorf("finished %d, error %q", f.finished, f.Audit.Error)
	}
	if page := c.get("/"); strings.Count(page, "sf-question-open") != 2 || strings.Count(page, `aria-invalid="true"`) != 3 {
		t.Error("the open questions are not marked")
	}
	c.send("change", "Audit", audit(map[string][2]string{"a": {"nc", "brak etykiety"}, "b": {"", ""}}))
	if f.Audit.Error != "Pytania bez odpowiedzi: 1." {
		t.Errorf("error %q", f.Audit.Error)
	}
	c.send("click", "Finish", audit(map[string][2]string{"a": {"nc", "brak etykiety"}, "b": {"ok", ""}}))
	if f.finished != 1 || f.Audit.Error != "" {
		t.Errorf("finished %d, error %q", f.finished, f.Audit.Error)
	}
	if kept["a"].Comment != "" || len(kept) != 1 {
		t.Error("an earlier copy of the answers has changed")
	}
}

// REQ: CTL-035
func TestChecklistRefusesWhatThePageMayNotSend(t *testing.T) {
	f := &auditTarget{}
	c := bindLive(t, checklistForm, f)
	c.send("change", "Audit", audit(map[string][2]string{"a": {"maybe", "x"}, "c": {"ok", ""}, "z": {"ok", ""}}))
	c.send("change", "Audit", map[string]any{"Audit": "[1"})
	c.send("change", "Audit", map[string]any{"Audit": "null"})
	if len(f.Audit.Answers) != 0 || f.answered != 0 {
		t.Errorf("accepted %v", f.Audit.Answers)
	}
	c.send("change", "Audit", audit(map[string][2]string{"a": {"ok", "</textarea><b>"}}))
	if page := c.get("/"); !strings.Contains(page, "&lt;/textarea&gt;&lt;b&gt;") || !strings.Contains(page, `<span data-sf-answered="">1</span> / 2`) {
		t.Error("the comment or the count is wrong")
	}
	f.closed = true
	c.get("/")
	c.send("change", "Audit", audit(map[string][2]string{"a": {"nc", ""}})) // state before the refresh
	c.send("change", "Audit", audit(map[string][2]string{"a": {"nc", ""}}))
	if f.Audit.Answers["a"].Value != "ok" {
		t.Error("a closed list has changed")
	}
}

func TestChecklistInTheFile(t *testing.T) {
	for source, code := range map[string]string{
		`<answer value="a"/><answer value="b"/>`:                                CodeMissingAttribute,
		`<answer value="a"/><item value="x"/>`:                                  CodeConflict,
		`<answer value="a"/><answer value="a"/><item value="x"/>`:               CodeConflict,
		`<answer value=""/><answer value="a"/><item value="x"/>`:                CodeBadValue,
		`<answer value="a" tone="red"/><answer value="b"/><item value="x"/>`:    CodeBadValue,
		`<answer value="a" comment="yes"/><answer value="b"/><item value="x"/>`: CodeBadValue,
		`<item value="x"/><item value="x"/>`:                                    CodeConflict,
	} {
		_, err := Parse(strings.NewReader(`<form name="F"><checklist name="A">` + source + `</checklist></form>`))
		if err == nil || !strings.Contains(err.Error(), code) {
			t.Errorf("%s: %v, want %s", source, err, code)
		}
	}
	form, err := Parse(strings.NewReader(`<form name="F"><checklist name="A" caption="L"><item value="x"/></checklist></form>`))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := form.HTML(&out, nil); err != nil || !strings.Contains(out.String(), "Not applicable") {
		t.Error("a list without answers of its own should offer yes, no and not applicable")
	}
}

// The icon is chosen by the meaning of the answer; an answer without a meaning stays with the circle.
// REQ: CTL-035
func TestChecklistIcons(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><checklist name="A" caption="L" icons="true">
  <answer value="a" tone="danger"/><answer value="b"/><item value="x"/></checklist></form>`))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := form.HTML(&out, nil); err != nil || strings.Count(out.String(), "sf-answer-icon") != 1 || !strings.Contains(out.String(), icons["error"]) {
		t.Errorf("icons: %v\n%s", err, out.String())
	}
	for _, tone := range tones {
		if icons[toneIcons[tone]] == "" {
			t.Errorf("tone %s has no icon", tone)
		}
	}
}

// Disabled and "read-only" are two states of the whole field, also where the browser knows only disabling.
// REQ: CTL-038
func TestDisabledAndReadOnlyDiffer(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F">
  <check name="A" caption="A" readonly="true"/><check name="B" caption="B" enabled="false"/><check name="C" caption="C" enabled="false" readonly="true"/><check name="D" caption="D"/>
</form>`))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := form.HTML(&out, nil); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`data-sf-node="A" class="sf-field sf-readonly"`, `data-sf-node="B" class="sf-field sf-disabled"`,
		`data-sf-node="C" class="sf-field sf-disabled"`, `data-sf-node="D" class="sf-field"`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the page lacks %s", want)
		}
	}
}

// Questions and answers stand on the page in the order of the file, also when they are mixed in it.
// REQ: CTL-035
func TestChecklistKeepsTheOrderOfTheFile(t *testing.T) {
	form, err := Parse(strings.NewReader(`<form name="F"><checklist name="A" caption="L">
  <item value="2" caption="Q2"/><answer value="b" caption="AB"/><item value="1" caption="Q1"/><answer value="a" caption="AA"/></checklist></form>`))
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := form.HTML(&out, nil); err != nil {
		t.Fatal(err)
	}
	rest := out.String()
	for _, want := range []string{">Q2<", "AB<", "AA<", ">Q1<", "AB<", "AA<"} {
		i := strings.Index(rest, want)
		if i < 0 {
			t.Fatalf("%s is missing or out of order", want)
		}
		rest = rest[i+len(want):]
	}
}
