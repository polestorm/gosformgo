# Requirements

Every requirement has an identifier `PREFIX-nnn`. Tests refer to them with `REQ: PREFIX-nnn`; the test
`TestRequirementsCovered` (`internal/project`) checks coverage in both directions.

| Prefix | File | Scope | Status |
|---|---|---|---|
| `FMT` | `format.md` | sform file: loading, vocabulary, contract, errors | accepted |
| `HTML` | `html.md` | HTML renderer: output, preview, escaping | accepted |
| `RUN` | `runtime.md` | binding to the program and events through the local server | accepted |
| `SAFE` | `safety.md` | dependencies, access to the server, hostile input | accepted except SAFE-003 |
| `API` | `api.md` | repository, code layout | accepted (API-001–004), the rest draft |
| `CTL` | `controls.md` | controls needed for the MVP and the grid component | accepted CTL-001–015, the rest draft |
| `APP` | `app.md` | program with many forms, instances, owner | accepted |
| `TXT` | `text.md` | text renderer: ASCII and Unicode, layout in a given width | accepted |
| `DATA` | `data.md` | form data document `*.sdata.xml` (ADR 0061) | accepted |

## Draft and accepted requirement

A file has a line `Status: szkic` (draft), `Status: przyjęte` (accepted) or `Status: wycofane` (withdrawn); the
Polish words are fixed keywords that the test reads (exactly these words, nothing else on the line). The line
applies to the tables below it, up to the next such line. `TestRequirementsCovered` requires a test only for
accepted requirements, but a `REQ:` reference to an identifier that does not exist is always an error.
An identifier once accepted does not change its meaning; a withdrawn requirement moves to the table
`Status: wycofane` with a note on what replaced it.

The requirements accepted on 2026-12-15 describe what the prototype does and what its tests check. A step of the plan
starts with a review of its drafts.
