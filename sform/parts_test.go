package sform

import (
	"encoding/json"
	"html"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// REQ: SAFE-003
// A position index from the page is digits only from [0, count): a sign, a space, "+" and a number too large give a
// refusal, also one that would overflow int.
func TestEventIndex(t *testing.T) {
	for _, c := range []struct {
		in    string
		count int
		want  int
		ok    bool
	}{
		{"0", 3, 0, true},
		{"2", 3, 2, true},
		{"02", 3, 2, true},
		{"3", 3, 0, false},
		{"", 3, 0, false},
		{"-1", 3, 0, false},
		{"+1", 3, 0, false},
		{" 1", 3, 0, false},
		{"1x", 3, 0, false},
		{"0", 0, 0, false},
		{"99999999999999999999999999", 3, 0, false},
	} {
		i, ok := eventIndex(c.in, c.count)
		if ok != c.ok || ok && i != c.want {
			t.Errorf("eventIndex(%q, %d) = %d, %v; want %d, %v", c.in, c.count, i, ok, c.want, c.ok)
		}
	}
	if verb, i := actArg("open:+1", 3); verb != "open" || i != -1 {
		t.Errorf("actArg(open:+1) = %q, %d", verb, i)
	}
}

// REQ: CTL-064
// The "collect" contract: the state the program draws in data-sf-text comes back from the page unchanged and changes
// nothing; the same shape with a typed result changes the value.
func TestCollectRoundTrip(t *testing.T) {
	q := &measureTarget{Parts: Measurements{Rows: []Measurement{{Feature: "Długość", Lower: decp("24.95"), Upper: decp("25.05")}}}}
	c := bindLive(t, `<form name="F">
  <measurements name="Parts" caption="Pomiary" decimals="2" onchange="Measured"/>
</form>`, q)
	m := regexp.MustCompile(`class="sf-measurements"[^>]*data-sf-text="([^"]*)" data-sf-collect`).FindStringSubmatch(c.page())
	if m == nil {
		t.Fatal("the page has no collected state")
	}
	sent := html.UnescapeString(m[1])
	var shape map[string]string
	if json.Unmarshal([]byte(sent), &shape) != nil || len(shape) != 1 {
		t.Fatalf("data-sf-text %q", sent)
	}
	c.send("change", "Parts", map[string]any{"Parts": sent})
	if q.changed != 0 || q.Parts.Rows[0].Result != nil {
		t.Errorf("the state sent back unchanged changed the value: %d, %v", q.changed, q.Parts.Rows[0].Result)
	}
	shape["Długość"] = "25,00"
	c.send("change", "Parts", measured(shape))
	if q.changed != 1 || q.Parts.Rows[0].Result == nil {
		t.Errorf("the same shape with a result: %d, %v", q.changed, q.Parts.Rows[0].Result)
	}
}

// REQ: TXT-001
// CRLF line ends and lone CR (text from the program from an older system) mean the same as LF: in a note
// and in text drawn with characters.
func TestLineEndings(t *testing.T) {
	if got := dedent("a\r  b\r\n  c"); got != "a\nb\nc" {
		t.Errorf("dedent: %q", got)
	}
	if got := clean("a\rb\r\nc\td"); got != "a\nb\nc d" {
		t.Errorf("clean: %q", got)
	}
}

// REQ: RUN-001
// A field of an element with rows that the program does not have gives a message of one shape: the name, the type and
// what the row struct requires.
func TestMissingFieldMessages(t *testing.T) {
	for typ, bind := range map[string]func(reflect.Value, string, Contract) (*binding, string){
		"Grid[R]": bindGrid, "Chart[R]": bindChart, "Calendar[R]": bindCalendar, "Lookup[R]": bindLookup,
	} {
		b, msg := bind(reflect.Value{}, "Rows", Contract{})
		if b != nil || !strings.HasPrefix(msg, "missing field: Rows sform."+typ+", where the struct R has ") {
			t.Errorf("%s: %q", typ, msg)
		}
	}
}
