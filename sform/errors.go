package sform

import (
	"fmt"
	"strings"
)

// Stable error codes. Messages are English; callers translate by code.
const (
	CodeXML              = "sform.xml"
	CodeUnknownElement   = "sform.unknown-element"
	CodeMisplacedElement = "sform.misplaced-element"
	CodeUnknownAttribute = "sform.unknown-attribute"
	CodeMissingAttribute = "sform.missing-attribute"
	CodeBadValue         = "sform.bad-value"
	CodeBadReference     = "sform.bad-reference"
	CodeDuplicateName    = "sform.duplicate-name"
	CodeNameConflict     = "sform.name-conflict"
	CodeUnexpectedText   = "sform.unexpected-text"
	CodeConflict         = "sform.conflict"
	CodeTooLarge         = "sform.too-large"
	CodeNotVariable      = "sform.not-variable" // the program changed an attribute the form does not name in var
	CodeWindowGone       = "sform.window-gone"  // a window shown with Window.ShowAndWait closed without the user's decision
	CodeSchema           = "sform.schema"       // an error of the schema check (UseSchemaChecker) with no nearer code
)

// Error is one problem found in a form file.
//
// Line is the line of the element the problem belongs to; for text where none is allowed, it is the line of the
// text itself. Column counts characters from 1 and is 0 when only the line is known: it is given for malformed
// XML and for unexpected text.
type Error struct {
	Code    string
	Line    int
	Column  int
	Message string
}

func (e *Error) Error() string {
	if e.Column > 0 {
		return fmt.Sprintf("line %d, column %d: %s [%s]", e.Line, e.Column, e.Message, e.Code)
	}
	return fmt.Sprintf("line %d: %s [%s]", e.Line, e.Message, e.Code)
}

// Errors is the list of all problems found in a form file, ordered by line.
type Errors []*Error

func (es Errors) Error() string {
	lines := make([]string, len(es))
	for i, e := range es {
		lines[i] = e.Error()
	}
	return strings.Join(lines, "\n")
}
