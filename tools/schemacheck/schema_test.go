package schemacheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/goxsdgo/xsd"
)

const root = "../.."

func compile(t *testing.T) *xsd.Set {
	t.Helper()
	set, err := xsd.Config{}.Compile(os.DirFS(filepath.Join(root, "schema")), "sform.xsd")
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func valid(t *testing.T, set *xsd.Set, src string) []xsd.Error {
	t.Helper()
	errs, err := set.Validate(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return errs
}

// REQ: FMT-006
func TestSchemaAcceptsEveryFormOfTheRepository(t *testing.T) {
	set := compile(t)
	count := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".sform.xml") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if _, err := sform.Parse(strings.NewReader(string(data))); err != nil {
			return nil // a file the library rejects need not pass the schema
		}
		count++
		for _, e := range valid(t, set, string(data)) {
			t.Errorf("%s:%d: %s %s", path, e.Line, e.Code, e.Message)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count < 40 {
		t.Errorf("only %d form files checked", count)
	}
	t.Logf("%d form files valid by the schema", count)
}

// REQ: FMT-006
func TestSchemaRejectsWhatTheVocabularyLacks(t *testing.T) {
	set := compile(t)
	for _, src := range []string{
		`<form name="F"><nosuch name="A"/></form>`,                                             // unknown element
		`<form name="F"><edit name="A" colour="red"/></form>`,                                  // unknown attribute
		`<form name="F"><buttons><button name="B" caption="B" type="print"/></buttons></form>`, // value not in the list
		`<form name="F"><edit name="A" visible="maybe"/></form>`,                               // neither true nor {Name}
		`<form name="F"><edit name="A"/><group><date name="A"/></group></form>`,                // the same name twice
		`<form></form>`,    // required name missing
		`<edit name="A"/>`, // file not starting with <form>
	} {
		if len(valid(t, set, src)) == 0 {
			t.Errorf("the schema should reject %s", src)
		}
	}
	// The same word type means different things on a column and on a button.
	ok := `<form name="F" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="sform.xsd">
  <grid name="T"><column field="A" caption="A" type="number" decimals="2"/></grid>
  <buttons><button name="B" caption="B" type="save" visible="{CanSave}"/></buttons>
</form>`
	if _, err := sform.Parse(strings.NewReader(ok)); err != nil {
		t.Fatal(err)
	}
	for _, e := range valid(t, set, ok) {
		t.Errorf("%d: %s %s", e.Line, e.Code, e.Message)
	}
}
