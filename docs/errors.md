# Error codes

Every problem found in a form file is an `sform.Error` with a stable code, the line in the file and a message in
English. A program may translate the message by the code.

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

`sform.too-large`: the file is over 1 MiB, has more than 10,000 elements or nests them deeper than 50 levels.
