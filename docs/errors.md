# Error codes

Every problem found in a form file is an `sform.Error` with a stable code, the line in the file and a message in
English. `Column` (characters, from 1) is given where the place is narrower than an element: malformed XML and text
where none is allowed, which is reported where the text starts; otherwise it is 0. A program may translate the message by the code.

| Code | Constant |
|---|---|
| `sform.xml` | `sform.CodeXML` |
| `sform.unknown-element` | `sform.CodeUnknownElement` |
| `sform.misplaced-element` | `sform.CodeMisplacedElement` |
| `sform.unknown-attribute` | `sform.CodeUnknownAttribute` |
| `sform.missing-attribute` | `sform.CodeMissingAttribute` |
| `sform.bad-value` | `sform.CodeBadValue` |
| `sform.bad-reference` | `sform.CodeBadReference` |
| `sform.duplicate-name` | `sform.CodeDuplicateName` |
| `sform.name-conflict` | `sform.CodeNameConflict` |
| `sform.unexpected-text` | `sform.CodeUnexpectedText` |
| `sform.conflict` | `sform.CodeConflict` |
| `sform.too-large` | `sform.CodeTooLarge` |
| `sform.not-variable` | `sform.CodeNotVariable` |
| `sform.window-gone` | `sform.CodeWindowGone` |
| `sform.schema` | `sform.CodeSchema` |

`sform.too-large`: the file is over 1 MiB, has more than 10,000 elements or nests them deeper than 50 levels.

`sform.not-variable`: the program tried to change an attribute the form keeps fixed. `Control.Set` returns it for
an attribute not named in `var` or given in braces; a change of `Visible`, `Enabled` or `ReadOnly` outside `var` is
undone and reported in `Runtime.Warnings` (ADR 0043).

`sform.window-gone`: a window shown with `Window.ShowAndWait` disappeared without the user's decision: it expired,
the owner's windows were closed or the program removed it (ADR 0047). The waiting procedure should give up what it
was doing rather than take it as a cancel.

`sform.schema`: the optional check by the XML Schema 1.1 (`sform.UseSchemaChecker`, module `xsdcheck`, ADR 0055)
found a problem that has no nearer code; the message names the rule of the recommendation, such as
`cvc-complex-type.5`.
