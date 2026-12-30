package sform

import (
	"go/ast"
	"go/importer"
	goparser "go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestDomainBoundary guards the boundary of the domain controls (ADR 0059): each registers itself in its own file
// <name>.go, no core file uses their declarations, and they themselves reach into the core only for what
// testdata/domain-api.txt lists. That list is an inventory of what a separate domain module would need: the seed of
// an extension API. A new entry is a deliberate decision, because it widens the future API; it is added by `go test
// -run TestDomainBoundary -update`, and the review of the change assesses it.
func TestDomainBoundary(t *testing.T) {
	fset := token.NewFileSet()
	var files []*ast.File
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := goparser.ParseFile(fset, n, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check("github.com/polestorm/gosformgo/sform", fset, files, info)
	if err != nil {
		t.Fatal(err)
	}

	domainFiles := map[string]bool{}
	for kind, e := range vocabulary {
		if e.domain == "" {
			continue
		}
		file := kind + ".go"
		if _, err := os.Stat(file); err != nil {
			t.Errorf("<%s> is a %s control, so it belongs in %s", kind, e.domain, file)
			continue
		}
		domainFiles[file] = true
	}
	if len(domainFiles) == 0 {
		t.Fatal("no domain controls: the test checks nothing")
	}

	fileOf := func(p token.Pos) string { return filepath.Base(fset.Position(p).Filename) }
	// name describes a package object as it stands on the list: a package declaration by name, a method and a field as
	// Type.name.
	name := func(o types.Object) string {
		switch o := o.(type) {
		case *types.Func:
			if recv := o.Type().(*types.Signature).Recv(); recv != nil {
				return typeName(recv.Type()) + "." + o.Name()
			}
		case *types.Var:
			if o.IsField() {
				return "field " + o.Name()
			}
		}
		return o.Name()
	}
	used := map[string]bool{}
	for id, o := range info.Uses {
		if o.Pkg() != pkg || !o.Pos().IsValid() {
			continue
		}
		user, from := fileOf(id.Pos()), fileOf(o.Pos())
		local := o.Parent() != nil && o.Parent() != pkg.Scope() // local variable, parameter
		switch {
		case local || user == from:
		case !domainFiles[user] && domainFiles[from]:
			t.Errorf("%s uses %s from the domain control %s", user, o.Name(), from)
		case domainFiles[user] && !domainFiles[from]:
			used[name(o)] = true
		}
	}
	var got []string
	for n := range used {
		got = append(got, n)
	}
	sort.Strings(got)
	const list = "testdata/domain-api.txt"
	if *update {
		if err := os.WriteFile(list, []byte(strings.Join(got, "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{}
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		allowed[l] = true
	}
	for _, n := range got {
		if !allowed[n] {
			t.Errorf("a domain control reaches the core through %s, which %s does not list (ADR 0059)", n, list)
		}
	}
}

func typeName(t types.Type) string {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if n, ok := t.(*types.Named); ok {
		return n.Obj().Name()
	}
	return t.String()
}
