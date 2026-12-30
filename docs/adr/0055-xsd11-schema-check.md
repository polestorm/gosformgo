# 0055 An XSD 1.1 schema with the parser's rules and checking with it as opt-in

Status: **accepted** · 2026-12-21 (Michał's request in the SFORM session; point 7: Michał's decision of the same day).
Extends ADR 0042 (vocabulary and XSD 1.0 schema).

## Context

Michał asked through the STUDIO session whether XSD 1.1 could replace the form validator in Go. We have our own
XSD 1.1 validator: goxsdgo v0.8.0 with the module `xsd11` (XPath 2.0 from goxpath3go, signed tags). The XSD session
described what it gives: assertions, conditional types, `xs:unique`/`xs:key`, fixed error codes (`cvc-assertion`),
line, column and path. Michał (2026-12-21): „chcę sprawdzić jak zadziała nasz XSD 1.1, ale chcę aby to była opcja
opt-in w sform, nawet do tego stopnia, żeby można było bez tego kompilować (jak dziś), bo nasz *xsd ciągnie *xml
oraz *xpath3, to może być gruba binarka” ("I want to check how our XSD 1.1 works, but I want it to be an opt-in
option in sform, even to the point that you can compile without it (as today), because our *xsd pulls in *xml and
*xpath3, it may be a fat binary").

## Decision

1. **[U] Opt-in, with no dependency in the library.** `sform` still depends only on the standard library (K8,
   `TestDependencies`). The validator is in a separate module `github.com/polestorm/gosformgo/xsdcheck` (directory
   `xsdcheck/`, its own `go.mod`, depends on goxsdgo v0.8.0 and goxsdgo/xsd11 v0.8.0). A program that does not import
   it has neither goxsdgo nor goxpath3go in its binary.
2. **[P] A hook in the core.** `sform.UseSchemaChecker(c SchemaChecker)` sets a function `func(src []byte) Errors`,
   which `Parse` calls after its own checks on the file text (when the XML is syntactically correct). A check error
   goes into the result only when the parser did not report an error with the same code: the parser remains the full
   check, the schema is a second opinion. `xsdcheck.Enable()` compiles the schema once and sets the hook; `Disable()`
   removes it; `Check(src)` checks without the hook.
3. **[P] Rules at the elements.** An element writes its rules in XPath 2.0 next to the checks in Go (`asserts` in
   `register`), rules for the whole form in `formAsserts` (placed on the root element, because an assertion sees only
   its own element and its content). Some rules follow from the registry (`assert.go`): an attribute allowed only with
   a value of another one (`When` in `Vocabulary`), `type` together with `onclick`, question options without a
   question, the same consent and refusal, a name together with a value in braces. `Vocabulary` exposes them as
   `ElementInfo.Asserts` (`AssertInfo`: `Test`, `Code`, `Message`).
4. **[P] A second schema.** `sform.Schema11` (`sform schema -xsd11`, file `schema/sform11.xsd`, guarded like
   `sform.xsd` by `TestSchemaIsCurrent`) is the 1.0 schema with `xs:assert`. An assertion test starts with an XPath
   comment with the parser's code and message: `(: sform.conflict: dragselect needs multiselect="true" :) not(...)`.
   goxsdgo returns the test in `Error.Value`, and `sform.AssertOf` reads the code and message from it. The 1.0 schema
   does not change, because editors (VS Code with lemminx) know only 1.0.
5. **[P] Codes.** An assertion error gets the code of the parser rule. Other schema errors get the nearest library
   code (an attribute outside the vocabulary `sform.unknown-attribute`, a value outside the type `sform.bad-value`, an
   element out of place `sform.misplaced-element` or `sform.unknown-element`, text `sform.unexpected-text`), and when
   there is none, a new code `sform.schema` with the code of the recommendation's rule in the message.
6. **[P] Comparison in the module's tests.** `xsdcheck` checks that every `*.sform.xml` file the parser accepts passes
   the 1.1 schema, and that for 32 broken rules the parser and the schema give the same code on the same line (form
   rules: on the `<form>` line). CI runs the module separately, like `tools/schemacheck`.

7. **[U] The parser in Go remains the full check; XSD 1.1 does not replace it** (Michał, 2026-12-21: „zostajemy przy
   obecnym układzie” – "we stay with the current arrangement"). Considered and rejected: moving the file checks from
   Go into assertions. Reasons:
   - the parser stays anyway, because it builds the tree and the contract (fields, procedures, types of values in
     braces); only about 100 places reporting an error would go;
   - the schema will not check agreement with the program, names across the whole form with their scopes,
     `name-conflict`, reference types, attributes inherited from containers (an assertion does not see ancestors),
     rules based on data in Go (forbidden shortcuts, formats, icons, `sform.Decimal`) or our size limits;
   - the messages would be generic (without the value that broke the rule, without a name suggestion), form rules
     would point to the `<form>` line, and one assertion gives one error instead of each repetition separately;
   - the library would lose K8 (goxsdgo, goxpath3go, goxmlgo, goregexgo), every program would pay about 3.1 MB and
     about 11 ms at start, and checking would depend on goxsdgo's 1.1 mode, released 2026-12-21 (KI-19);
   - rules in XPath are text with no check at Go compile time, and an element added through `register(...)` would
     have to be able to write them.

   The gain from giving it up (checking the format without Go, in any XSD 1.1 validator) is already given by
   `schema/sform11.xsd` in the current arrangement: the parser is the full check, the 1.1 schema carries the same
   rules outside Go, and the `xsdcheck` module allows comparing one with the other.

8. **[U] Control names in the schema** (Michał, 2026-12-21). Both schemas (1.0 and 1.1) have on `<form>` an
   `xs:unique` with a selector over all named elements that cannot stand in the scope of a grid or a record list
   (`formNamed` in `schema.go`; today only `<action>` drops out). An XSD selector knows no conditions, so an element
   that could stand both in the form and in a row would not enter it at all; a new such element will reduce coverage,
   but will not give a false rejection. The error `cvc-identity-constraint.4.1` is `sform.duplicate-name`, on the line
   of the second name, as in the parser.

## What the schema does not express (stays only in the parser)

- everything that depends on the program: record fields in Go, references `{Field}`, `var` on the program side,
  `not-variable`;
- uniqueness of names in a grid row and in a record list (`<action>` in a grid) and `name-conflict` (the same name as
  a control and a procedure); since 2026-12-21 the names of form controls are guarded by `xs:unique` on `<form>` in
  both schemas (point 8);
- `var` rules (repetitions, `all` with others, a fixed attribute), checklist, matrix, number slider bounds, date step
  in minutes, position in the menu and status bar, size limits;
- the message: for an assertion the same meaning as in the parser, but more general (e.g. without the name of the
  repeated value).

## Measurement (2026-12-21, M4, approximate)

- Binary with only `sform.Parse`: 8.93 MB; with `xsdcheck.Enable()`: 12.00 MB (`-trimpath -ldflags="-s -w"`), i.e.
  +3.1 MB.
- 45 repository files checked with the 1.1 schema in 7.5 ms in total (about 0.17 ms per file); starting the program
  with schema compilation costs about 11 ms more (20 runs, 0.67 s versus 0.46 s).
- The schema has 70 assertions.

## Consequences

- A new rule in the parser should get an assertion when it can be written in XPath; the `xsdcheck` module test will
  catch a divergence only for rules on the case list, so we add a case together with the rule.
- The editor (STUDIO) can turn on `xsdcheck` to check how XSD 1.1 behaves, without changing the result for correct
  files.
