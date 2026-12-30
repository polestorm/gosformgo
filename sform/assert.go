package sform

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
)

// Rules for the XSD 1.1 schema (ADR 0055). The parser checks everything itself, in Go; the assertions are the same
// rules written in XPath 2.0, so that an external validator (the xsdcheck module, opt-in) or an XML editor that
// knows XSD 1.1 can check them without the library. An element writes its rules next to its own check (the asserts
// field) or form rules (formAsserts, checked on the root element); some rules follow from the registry (assertsOf).

// AssertInfo is one rule of an element written as an XPath 2.0 test, as the XSD 1.1 schema states it
// (Schema11): the element is valid when Test is true. Code and Message are the error the parser gives for
// the same rule. Rules that need the program, or names across the whole form, are not stated this way.
type AssertInfo struct {
	Test, Code, Message string
}

// assertsOf collects the rules of an element: those following from the registry, then its own; for the root
// element also the form rules of all elements (in name order).
func assertsOf(e *element) []AssertInfo {
	var out []AssertInfo
	specs, when := variants(e)
	for _, key := range slices.Sorted(maps.Keys(when)) {
		cond := whenTest(when[key])
		out = append(out, AssertInfo{fmt.Sprintf("not(@%s) or %s", key, cond), CodeUnknownAttribute,
			fmt.Sprintf("%q is allowed only with %s", key, strings.Join(when[key], " or "))})
		if specs[key].required {
			out = append(out, AssertInfo{fmt.Sprintf("@%s or not(%s)", key, cond), CodeMissingAttribute,
				fmt.Sprintf("%q is required with %s", key, strings.Join(when[key], " or "))})
		}
	}
	_, typed := specs["type"]
	_, click := specs["onclick"]
	if e.clickable && typed && click {
		out = append(out, AssertInfo{"not(@type and @onclick)", CodeConflict,
			"type and onclick: a standard action or a procedure, not both"})
	}
	if _, ok := specs["confirmskip"]; ok {
		var opts []string
		for _, k := range slices.Sorted(maps.Keys(confirmOptions)) {
			opts = append(opts, "@"+k)
		}
		ask := "@confirm or @confirmdelete"
		if _, ok := specs["confirm"]; !ok {
			ask = "@confirmdelete"
		} else if _, ok := specs["confirmdelete"]; !ok {
			ask = "@confirm"
		}
		out = append(out,
			AssertInfo{fmt.Sprintf("not(%s) or %s", strings.Join(opts, " or "), ask), CodeConflict,
				"the options of a question need a question: confirm or confirmdelete"},
			AssertInfo{"not(string(@confirmyes) != '' and not(starts-with(string(@confirmyes), '{')) and not(starts-with(string(@confirmno), '{')) and string(@confirmyes) = string(@confirmno))",
				CodeConflict, "confirmyes and confirmno are the same text"})
	}
	if v, ok := specs["value"]; ok && e.control && v.ref {
		if _, named := specs["name"]; named {
			out = append(out, AssertInfo{"not(@name and starts-with(string(@value), '{'))", CodeConflict,
				"a control with a name takes its value from its field; a value in braces is for a control without a name"})
		}
	}
	out = append(out, e.asserts...)
	if e.root {
		for _, other := range slices.Sorted(maps.Keys(vocabulary)) {
			out = append(out, vocabulary[other].formAsserts...)
		}
	}
	return out
}

// whenTest writes a list of "key=value" conditions as an XPath test: the attribute has one of the values.
func whenTest(conds []string) string {
	byKey := map[string][]string{}
	for _, c := range conds {
		k, v, _ := strings.Cut(c, "=")
		byKey[k] = append(byKey[k], "'"+v+"'")
	}
	var parts []string
	for _, k := range slices.Sorted(maps.Keys(byKey)) {
		parts = append(parts, fmt.Sprintf("string(@%s) = (%s)", k, strings.Join(byKey[k], ", ")))
	}
	return strings.Join(parts, " or ")
}

// SchemaChecker checks the text of a form file against a schema, apart from the parser; see UseSchemaChecker.
type SchemaChecker func(src []byte) Errors

var schemaChecker atomic.Pointer[SchemaChecker]

// UseSchemaChecker makes Parse check every form file with c as well, after its own checks; nil turns it off. The
// module github.com/polestorm/gosformgo/xsdcheck gives one that validates by the XSD 1.1 schema (Schema11),
// so that a program which does not want it carries no XML Schema validator. An error of the checker is added
// unless the parser already gave an error with the same code: the parser stays the full check, the schema is a
// second opinion.
func UseSchemaChecker(c SchemaChecker) {
	if c == nil {
		schemaChecker.Store(nil)
		return
	}
	schemaChecker.Store(&c)
}

// checkBySchema adds the errors of the external check whose code the parser did not report.
func (p *parser) checkBySchema(src []byte) {
	c := schemaChecker.Load()
	if c == nil {
		return
	}
	have := map[string]bool{}
	for _, e := range p.errs {
		have[e.Code] = true
	}
	for _, e := range (*c)(src) {
		if !have[e.Code] {
			p.errs = append(p.errs, e)
		}
	}
}
