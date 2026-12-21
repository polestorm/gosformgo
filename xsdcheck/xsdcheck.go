// Package xsdcheck checks form files by the XML Schema 1.1 of the format (sform.Schema11) with goxsdgo, as a
// second opinion next to the parser of gosformgo. It is a separate module, opt-in: a program that does not import
// it carries no XML Schema validator (goxsdgo with goxpath3go, about the size of a small program).
//
//	if err := xsdcheck.Enable(); err != nil { ... } // from now on sform.Parse also validates by the schema
//
// Errors of the schema come back as sform.Error values: an assertion with the code and message of the
// parser's rule, other errors with the nearest code of the library (an attribute not allowed is
// sform.unknown-attribute, a value out of its type sform.bad-value), and sform.schema when there is none; the
// message then names the rule of the recommendation.
package xsdcheck

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/polestorm/gosformgo/sform"
	"github.com/polestorm/goxsdgo/xsd"
	"github.com/polestorm/goxsdgo/xsd11"
)

var (
	once   sync.Once
	schema *xsd.Set
	failed error
)

// Schema returns the compiled XML Schema 1.1 of the format; it is compiled once and shared.
func Schema() (*xsd.Set, error) {
	once.Do(func() {
		var b bytes.Buffer
		if failed = sform.Schema11(&b); failed != nil {
			return
		}
		fsys := fstest.MapFS{"sform11.xsd": {Data: b.Bytes()}}
		schema, failed = xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath()}.Compile(fsys, "sform11.xsd")
	})
	return schema, failed
}

// Enable makes sform.Parse check every form file by the schema as well (sform.UseSchemaChecker).
func Enable() error {
	if _, err := Schema(); err != nil {
		return err
	}
	sform.UseSchemaChecker(Check)
	return nil
}

// Disable turns the check off again.
func Disable() { sform.UseSchemaChecker(nil) }

// Check validates the text of a form file by the schema and gives its errors in the library's terms.
func Check(src []byte) sform.Errors {
	set, err := Schema()
	if err != nil {
		return sform.Errors{{Code: sform.CodeSchema, Line: 1, Message: err.Error()}}
	}
	errs, err := set.Validate(bytes.NewReader(src))
	var out sform.Errors
	for _, e := range errs {
		out = append(out, convert(e))
	}
	if err != nil {
		out = append(out, &sform.Error{Code: sform.CodeSchema, Line: 1, Message: err.Error()})
	}
	return out
}

func convert(e xsd.Error) *sform.Error {
	out := &sform.Error{Code: codeOf(e), Line: e.Line, Column: e.Column, Message: e.Message}
	if e.Code == "cvc-assertion" {
		if code, message, ok := sform.AssertOf(e.Value); ok {
			out.Code, out.Message = code, "<"+e.Name+">: "+message
		}
	}
	if out.Code == sform.CodeSchema {
		out.Message = fmt.Sprintf("%s (%s)", e.Message, e.Code)
	}
	return out
}

// codeOf daje najbliższy kod biblioteki dla błędu schematu.
func codeOf(e xsd.Error) string {
	c := e.Code
	switch {
	case c == "cvc-assertion":
		return sform.CodeConflict
	case c == "cvc-complex-type.3.2.1", c == "cvc-complex-type.3.2.2", c == "cvc-attribute.1":
		return sform.CodeUnknownAttribute
	case c == "cvc-complex-type.4":
		return sform.CodeMissingAttribute
	case c == "cvc-complex-type.2.1", c == "cvc-complex-type.2.3":
		return sform.CodeUnexpectedText
	case c == "cvc-complex-type.2.4", c == "cvc-elt.1":
		if known(e.Name) {
			return sform.CodeMisplacedElement
		}
		return sform.CodeUnknownElement
	case strings.HasPrefix(c, "cvc-datatype-valid"), c == "cvc-enumeration-valid", c == "cvc-pattern-valid",
		c == "cvc-length-valid", c == "cvc-attribute.4", c == "cvc-assertions-valid", strings.HasPrefix(c, "cvc-type"):
		return sform.CodeBadValue
	case strings.HasPrefix(c, "cvc-identity-constraint"):
		return sform.CodeDuplicateName
	}
	return sform.CodeSchema
}

var (
	namesOnce sync.Once
	names     map[string]bool
)

func known(name string) bool {
	namesOnce.Do(func() {
		names = map[string]bool{}
		for _, e := range sform.Vocabulary() {
			names[e.Name] = true
		}
	})
	return names[name]
}
