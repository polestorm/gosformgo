# Requirements: repository and code layout

Status: accepted

| Id | Requirement |
|---|---|
| API-001 | Every accepted requirement has a test, and every `REQ:` reference points to an existing requirement. |
| API-002 | The root directory holds at most `LICENSE`, `NOTICE`, `README.md` and `go.mod`; the skeleton of `docs/` and `requirements/` is in place; the licence is Apache 2.0. |
| API-003 | Every `go.mod` has `go 1.26`; CI tests on 1.26 and the current release. |
| API-004 | Every element of the format describes itself in its own file and enters itself in the registry: attributes and rules, the type on the program side, drawing in HTML, a fragment of the stylesheet and the script. The core (parser, renderer, binding, skeleton) does not name any element except `<form>` (point 19a, K7). Accepted 2026-12-15. |
| API-007 | `Vocabulary` describes every element: attributes with a type, a list of values and a condition (`When`), always fixed (`Fixed`), a default value, whether they take braces (`Program`), the attribute `var` with a list of allowed names, children, text content, events with a name and a row number, the root element (ADR 0042, 0043). The contract gives the variable attributes of every named control. |
| API-008 | `Vocabulary` describes elements, attributes and list values in English (`Doc`, `ValueDocs`), and the XSD schema writes these descriptions as `xs:documentation`; the description of a shared attribute stands once, an element may refine it; every element has a description of its own and of each of its attributes. |
| API-009 | `Vocabulary` gives the editor palette group (`Category`, ADR 0042 point 8) from the list `Categories` (`fields`, `layout`, `actions`, `views`, `records`, `window`) for every element that stands on its own in a form; parts of other elements and the form have it empty. |
| API-006 | `Window.Snapshot` and `Window.Changes` give the changes of the form's values in the user's words: the field's label and the names of items, and from texts and tables only the lines that differ. The snapshot survives being written to JSON, and passwords are not in it. |

Status: draft

| Id | Requirement |
|---|---|
| API-005 | A new attribute of a control is opt-in and names a function or an intent with a value from a named list, not a look (point 19a). |
