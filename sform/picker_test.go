package sform

import (
	"strings"
	"testing"
	"time"
)

const pickerForm = `<form name="F"><date name="Day"/><date name="Hour" as="time" step="15"/><date name="Fixed" readonly="true"/>
<grid name="Rows" editable="true" editing="always"><column field="Due" type="date"/></grid>
<grid name="Seen" filterable="true"><column field="Due"/></grid></form>`

type pickerTarget struct {
	Day, Hour, Fixed Date
	Rows, Seen       Grid[struct{ Due time.Time }]
}

// The program turns on the library's popup; without it the field is as it was before.
// REQ: CTL-028
func TestDatePickerIsTheChoiceOfTheProgram(t *testing.T) {
	form, err := Parse(strings.NewReader(pickerForm))
	if err != nil {
		t.Fatal(err)
	}
	f := &pickerTarget{}
	f.Rows.Rows = append(f.Rows.Rows, struct{ Due time.Time }{})
	rt, err := Bind(form, f)
	if err != nil {
		t.Fatal(err)
	}
	rt.Lang = "pl"
	if html := rt.render().html; strings.Contains(html, "sf-picker") || !strings.Contains(html, `type="time" class="sf-input sf-date" step="900"`) {
		t.Errorf("without the picker:\n%s", html)
	}
	rt.DatePicker = true
	html := rt.render().html
	for _, id := range []string{"sf-F-Day", "sf-F-Hour", "sf-F-Fixed", "sf-F-Rows-0-Due", "sf-F-Seen-filter-Due"} {
		if !strings.Contains(html, `data-sf-picker="`+id+`"`) || !strings.Contains(html, `id="`+id+`"`) {
			t.Errorf("no window for %s", id)
		}
	}
	if strings.Count(html, "</svg></button></span>") != 5 || !strings.Contains(html, "Teraz") {
		t.Errorf("the buttons:\n%s", html)
	}
	if i := strings.Index(html, `data-sf-picker="sf-F-Fixed"`); !strings.Contains(html[i:i+600], " disabled>") {
		t.Error("a read-only field opens the window")
	}
	app := NewApp("pl")
	app.DatePicker = true
	added, err := app.Add(form, &pickerTarget{})
	if err != nil || !added.DatePicker {
		t.Errorf("the setting of the program does not reach the form: %v", err)
	}
}

// REQ: CTL-028
func TestDateStep(t *testing.T) {
	for attrs, ok := range map[string]bool{`as="time" step="5"`: true, `as="datetime" step="1"`: true, `as="datetime" step="30"`: true,
		`step="5"`: false, `as="time" step="7"`: false, `as="time" step="0"`: false, `as="time" step="60"`: false} {
		_, err := Parse(strings.NewReader(`<form name="F"><date name="D" ` + attrs + `/></form>`))
		if (err == nil) != ok || err != nil && !strings.Contains(err.Error(), "step") {
			t.Errorf("%s: %v", attrs, err)
		}
	}
}
