# 0059. Domain controls: a boundary in the core, modules later

Date: 2026-12-21. State: accepted [U] (Michał, 2026-12-21).

## Context

The QMS controls (ADR 0056) were meant to be general, but some of them belong to a single domain. From the QMS list,
the general ones turned out to be the due date `duedays`, `<links>`, `<lifecycle>`, `<diff>`, `<tiles>`, `<comments>`
and `<wizard>`; the domain ones are `<measurements>` (a measurement with tolerance) and `<causes>` (5 × why, i.e.
cause analysis, root cause analysis). The names of domain elements sound as general as `<group>` or `<row>`, and the
basic vocabulary would grow with solutions from narrow domains.

Considered:

- **a shared tag with the type in an attribute** (`<control family="QMS" type="RCA">`): rejected; it breaks the agreed
  decision "an element is a kind of control, an attribute is an option" (ADR 0002–0006), the schema will not say
  which attributes fit the type, and in the program each type has its own value type anyway;
- **macros assembled from smaller parts in the file**: rejected; that is logic in the form file (parameters,
  substitutions), which the format does not allow;
- **XML namespaces** (`<qms:whys xmlns:qms="…">`): the right notation in the file, but the prefix alone separates
  nothing as long as the same package draws the basic and the domain elements. It makes sense only with a separate
  module that provides the namespace's elements through a public extension API. Checked: `encoding/xml` resolves
  prefixes (sform already carries the namespace address into the element name), but does not report an undeclared
  prefix, which would have to be checked ourselves; goxsdgo checks schemas with many namespaces, goxpathgo and
  goxpath3go support them through a prefix map.

The control's behaviour (e.g. in `<causes>`: after the n-th answer the question n+1 appears) is described in Go, on
the server: the `accept` hook takes the values, `render` draws the state, the core sends the replacement, and the page
only inserts the HTML. XSD describes what may be written, and the requirements (`requirements/`) describe in prose
what the control does; for another implementation of the format the contract is the schema and the requirements.

## Decision

1. **[U] For now no modules, no extension API and no namespaces.** Two domain controls do not justify it: a public
   API would freeze part of the core, and namespaces would affect STUDIO, SLOGIC and the schema. The names stay
   (`<causes>`, `<measurements>`), form files without `xmlns`.
2. **[U] The boundary is written down and guarded.** A domain control has the field `domain` in the registry (today
   `"qms"`), registers itself in its own file `<name>.go` and has its own CSS. `TestDomainBoundary` (through
   `go/types`) checks that:
   - no core file uses declarations of domain controls;
   - a domain control reaches into the core only for what `sform/testdata/domain-api.txt` lists.
3. **The list `domain-api.txt` is an inventory, not an API design.** The first version (105 entries) shows how deeply
   two controls reach into the core today: the registry, attribute descriptions, `Control`, the HTML writer, the text
   renderer, number formatting, `rt.force`. A new entry (`go test ./sform -run TestDomainBoundary -update`) widens the
   future API, so the change review assesses it. When splitting off, this list has to be narrowed to a deliberately
   designed API.
4. **[U] Condition for returning to the topic**, when any of these happens:
   - there are about five domain controls;
   - a second domain appears;
   - a program needs sform without them (size, module validation in QMS).

   Then the plan: first a narrow extension API in the core (attribute descriptions, value type, behaviour hooks
   `accept` and `event`, drawing through a restricted HTML writer with ready parts, text drawing, CSS; without access
   to the replacement mechanism and without own JavaScript except for exceptions), verified by moving these controls
   to a separate module switched on by the program (e.g. `qms.Enable(app)`); then a namespace in the file with a
   separate schema and a requirements file for the domain.

## Number of questions in `<causes>`

[U] (Michał, 2026-12-21): it stays as it is: `steps` (2–20), default 5. The five comes from the name of the method,
not from the standard (ISO 9001 clause 10.2.1 b requires determining the causes without naming a method; 8D and AIAG
CQI-20 mention 5 × why without a number of steps). If it turns out to be needed, the control will move to the QMS
module (point 4) or the manual will describe the default value.
