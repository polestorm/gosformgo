package main

import (
	"testing"

	"github.com/polestorm/gosformgo/sform"
)

// Rules of the nonconformity report that the form file does not describe.
func TestNonconformityRules(t *testing.T) {
	f := &NonconformityForm{}
	if _, err := sform.Bind(parse(nonconformityForm), f); err != nil {
		t.Fatal(err)
	}
	if f.stage != ncReported || f.IsHeld() || len(f.History.Entries) != 1 || f.missing() != "" {
		t.Fatalf("a new card: stage %d, history %d, %q", f.stage, len(f.History.Entries), f.missing())
	}
	f.enter(ncHeld, "Wstrzymanie", "")
	f.Severity.Value = "major"
	f.Actions.Rows = []NCAction{{Kind: "correction"}}
	if f.missing() == "" {
		t.Error("a major nonconformity needs a corrective action")
	}
	f.Actions.Rows = append(f.Actions.Rows, NCAction{Kind: "corrective", Done: true})
	if text := f.missing(); text != "" {
		t.Errorf("the decision should be possible: %s", text)
	}
	f.enter(ncDecided, "Decyzja", "")
	if f.missing() == "" {
		t.Error("the card cannot be closed with an open action")
	}
	f.Actions.Rows[0].Done = true
	if text := f.missing(); text != "" || f.History.Entries[2].What != "Decyzja" {
		t.Errorf("the card should be ready to close: %s, %+v", text, f.History.Entries[2])
	}
	f.Source.Value = "audit"
	if f.ConcernsBatch() || len(f.Decisions()) != 2 {
		t.Error("an audit finding has no batch and its own decisions")
	}
}
