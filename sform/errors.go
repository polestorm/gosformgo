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
)

// Error is one problem found in a form file.
type Error struct {
	Code    string
	Line    int
	Message string
}

func (e *Error) Error() string {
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
