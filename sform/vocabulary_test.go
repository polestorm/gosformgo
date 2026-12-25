package sform

import (
	"slices"
	"testing"
)

// Każdy element, który stoi sam w formularzu (w treści, na górze, na dole albo jako całe okno), ma grupę palety
// z listy; części innych elementów i sam formularz jej nie mają.
// REQ: API-009
func TestElementCategories(t *testing.T) {
	for name, e := range vocabulary {
		placed := e.flow || e.top || e.bottom || e.window || e.masthead
		switch {
		case placed && !slices.Contains(Categories, e.category):
			t.Errorf("<%s> has the category %q", name, e.category)
		case !placed && e.category != "":
			t.Errorf("<%s> is a part of another element but has the category %q", name, e.category)
		}
	}
}
