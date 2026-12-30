package sform

import (
	"errors"
	"strings"
	"testing"
)

// TestIntegerBounds: a number that the drawing repeats (lines of a field and of a log, decimal places) has an
// upper limit in the file, in the vocabulary description and in the schema (ADR 0042 point 9).
// REQ: SAFE-003
func TestIntegerBounds(t *testing.T) {
	for _, c := range []struct {
		xml string
		ok  bool
	}{
		{`<edit name="A" lines="100"/>`, true},
		{`<edit name="A" lines="101"/>`, false},
		{`<edit name="A" lines="166660" format="markdown"/>`, false},
		{`<debug lines="100"/>`, true},
		{`<debug lines="101"/>`, false},
		{`<number name="A" decimals="200"/>`, true},
		{`<number name="A" decimals="201"/>`, false},
		{`<grid name="T"><column field="A" decimals="201" summary="avg"/></grid>`, false},
		{`<measurements name="M" decimals="201"/>`, false},
	} {
		_, err := Parse(strings.NewReader("<form name=\"F\">\n" + c.xml + "\n</form>"))
		if c.ok {
			if err != nil {
				t.Errorf("%s: %v", c.xml, err)
			}
			continue
		}
		var errs Errors
		if !errors.As(err, &errs) || !hasCode(errs, CodeBadValue) || errs[len(errs)-1].Line != 2 {
			t.Errorf("%s: want %s on line 2, got %v", c.xml, CodeBadValue, err)
		}
	}
	for _, e := range Vocabulary() {
		for _, a := range e.Attributes {
			want := map[string]int{"edit/lines": maxLines, "debug/lines": maxLines, "number/decimals": maxPlaces}[e.Name+"/"+a.Name]
			if want != 0 && a.Max != want {
				t.Errorf("%s %s: Max %d, want %d", e.Name, a.Name, a.Max, want)
			}
		}
	}
	var schema strings.Builder
	if err := Schema(&schema); err != nil || !strings.Contains(schema.String(), `<xs:maxInclusive value="100"/>`) {
		t.Error("the schema does not bound lines")
	}
}
