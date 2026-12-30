package sform

import (
	"slices"
	"testing"
)

// Every element that stands alone in a form (in the content, at the top, at the bottom or as the whole window) has
// a palette group from the list; parts of other elements and the form itself have none.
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
