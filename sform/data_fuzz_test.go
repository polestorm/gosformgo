package sform

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A hostile data document (SAFE-003): a *.sdata.xml file comes from outside just like a form file.

// dataPair is a form from the gallery together with its data: a fuzzer seed and the form the data is loaded into.
type dataPair struct {
	file string
	form *Form
	data string
}

func seedData(t testing.TB) []dataPair {
	files, _ := filepath.Glob("../cmd/sformdemo/gallery/*.sdata.xml")
	if len(files) == 0 {
		t.Fatal("the gallery data is not here")
	}
	var out []dataPair
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		src, err := os.ReadFile(strings.TrimSuffix(name, ".sdata.xml") + ".sform.xml")
		if err != nil {
			continue // data without its own form (e.g. a second set for the same one)
		}
		form, err := Parse(bytes.NewReader(src))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out = append(out, dataPair{filepath.Base(name), form, string(data)})
	}
	return out
}

// checkData: a document either has errors with a code and a line, or is written back in a form that reads the same
// and writes the same to the byte; loaded into the form it gives an answer without a panic, and the page is safe.
func checkData(form *Form, doc string) (msg string) {
	defer func() {
		if p := recover(); p != nil {
			msg = fmt.Sprintf("panic: %v\n%s", p, frames())
		}
	}()
	d, err := ReadData(strings.NewReader(doc))
	if err != nil {
		return poorErrors(err, doc)
	}
	var first, second bytes.Buffer
	if _, err := d.WriteTo(&first); err != nil {
		return "write: " + err.Error()
	}
	again, err := ReadData(bytes.NewReader(first.Bytes()))
	if err != nil {
		return fmt.Sprintf("the written document does not read: %v\n%s", err, first.Bytes())
	}
	if _, err := again.WriteTo(&second); err != nil || !bytes.Equal(first.Bytes(), second.Bytes()) {
		return fmt.Sprintf("the document changes when read again:\n%s\n---\n%s", first.Bytes(), second.Bytes())
	}
	rt, err := Preview{Data: d}.Run(form)
	if err != nil {
		var all Errors
		if errors.As(err, &all) {
			return poorErrors(err, doc)
		}
		return "" // a form whose preview does not start (BindError) does not depend on the data
	}
	if msg := (&session{rt}).page(); msg != "" {
		return msg
	}
	var out bytes.Buffer
	if _, err := rt.Data().WriteTo(&out); err != nil {
		return "the data of the form: " + err.Error()
	}
	if _, err := ReadData(&out); err != nil {
		return fmt.Sprintf("the data of the form does not read: %v", err)
	}
	return ""
}

func poorErrors(err error, doc string) string {
	var all Errors
	if !errors.As(err, &all) || len(all) == 0 {
		return fmt.Sprintf("not a list of errors: %v", err)
	}
	for _, e := range all {
		if !strings.HasPrefix(e.Code, "sform.") || e.Line < 1 || e.Line > strings.Count(doc, "\n")+1 || e.Message == "" {
			return fmt.Sprintf("a poor error: %#v", e)
		}
	}
	return ""
}

// REQ: SAFE-003
func TestGalleryDataIsClean(t *testing.T) {
	for _, p := range seedData(t) {
		if msg := checkData(p.form, p.data); msg != "" {
			t.Errorf("%s: %s", p.file, msg)
		}
	}
}

// REQ: SAFE-003
func FuzzData(f *testing.F) {
	pairs := seedData(f)
	for i, p := range pairs {
		f.Add(uint8(i), p.data)
	}
	f.Fuzz(func(t *testing.T, which uint8, doc string) {
		p := pairs[int(which)%len(pairs)]
		if msg := checkData(p.form, doc); msg != "" {
			t.Error(msg)
		}
	})
}
