package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestRootFiles: w katalogu głównym leżą najwyżej LICENSE, NOTICE, README.md i go.mod; pliki ukryte się nie
// liczą. Szkielet docs/ i requirements/ jest na miejscu. Przeniesiony z gosettingsgo.
// REQ: API-002
func TestRootFiles(t *testing.T) {
	allowed := []string{"LICENSE", "NOTICE", "README.md", "go.mod"}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if !slices.Contains(allowed, e.Name()) {
			t.Errorf("file %s does not belong in the repository root (allowed: %v)", e.Name(), allowed)
		}
	}
	for _, p := range []string{
		"LICENSE", "NOTICE", "README.md", "go.mod",
		"docs/adr/0001-scope-and-acceptance.md", "docs/adr/open-questions.md", "docs/roadmap.md",
		"docs/testing.md", "docs/test-log.md", "docs/provenance.md", "docs/methodology.md", "docs/CHANGELOG.md",
		"requirements/README.md", ".github/workflows/test.yml",
	} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	if !strings.Contains(readFile(t, "LICENSE"), "Apache License") || !strings.Contains(readFile(t, "LICENSE"), "Version 2.0") {
		t.Error("LICENSE is not the Apache License 2.0")
	}
}

// TestGoVersion: każdy go.mod w repozytorium ma „go 1.26”; CI testuje na 1.26 i bieżącym wydaniu.
// REQ: API-003
func TestGoVersion(t *testing.T) {
	var mods []string
	filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (p == "out" || (strings.HasPrefix(d.Name(), ".") && p != ".")) {
			return filepath.SkipDir
		}
		if !d.IsDir() && d.Name() == "go.mod" {
			mods = append(mods, p)
		}
		return nil
	})
	if len(mods) == 0 {
		t.Fatal("no go.mod found")
	}
	for _, m := range mods {
		if !slices.Contains(strings.Split(readFile(t, m), "\n"), "go 1.26") {
			t.Errorf("%s: want the line \"go 1.26\"", m)
		}
	}
	if !strings.Contains(readFile(t, ".github/workflows/test.yml"), `go: ["1.26", "stable"]`) {
		t.Error(`CI does not test on ["1.26", "stable"]`)
	}
}

// TestDependencies: moduł zależy wyłącznie od biblioteki standardowej (ADR 0001 pkt 2, K8).
// REQ: SAFE-001
func TestDependencies(t *testing.T) {
	if strings.Contains(readFile(t, "go.mod"), "require") {
		t.Error("go.mod requires another module; only the standard library is allowed")
	}
	if _, err := os.Stat("go.sum"); err == nil {
		t.Error("go.sum exists although the module has no dependencies")
	}
}
