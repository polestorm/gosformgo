package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestRootFiles: the root directory holds at most LICENSE, NOTICE, README.md, go.mod and go.sum (the module has a
// dependency, ADR 0067); hidden files do not count. The skeleton of docs/ and requirements/ is in place. Moved
// from gosettingsgo.
// REQ: API-002
func TestRootFiles(t *testing.T) {
	allowed := []string{"LICENSE", "NOTICE", "README.md", "go.mod", "go.sum"}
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

// TestGoVersion: every go.mod in the repository has „go 1.26”; CI tests on 1.26 and the current release.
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

// TestDependencies: the core depends only on the standard library and on go*go family modules from the list,
// each from a released tag, not from a pseudo-version (ADR 0001 point 2, K8; ADR 0067).
// REQ: SAFE-001
func TestDependencies(t *testing.T) {
	allowed := map[string]bool{"github.com/polestorm/godecimalgo": true}
	release := regexp.MustCompile(`^v\d+\.\d+\.\d+$`)
	for line := range strings.Lines(readFile(t, "go.mod")) {
		f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line), "require "))
		if len(f) < 2 || !strings.Contains(f[0], ".") || f[0] == "module" {
			continue
		}
		if !allowed[f[0]] {
			t.Errorf("go.mod requires %s; only the standard library and the listed go*go modules are allowed", f[0])
		}
		if !release.MatchString(f[1]) {
			t.Errorf("go.mod requires %s %s; only a released tag is allowed", f[0], f[1])
		}
	}
	for line := range strings.Lines(readFile(t, "go.sum")) {
		if f := strings.Fields(line); len(f) > 0 && !allowed[f[0]] {
			t.Errorf("go.sum lists %s", f[0])
		}
	}
}
