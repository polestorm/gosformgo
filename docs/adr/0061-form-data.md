# 0061. Form data in XML

Date: 2026-12-22. State: notation accepted [U] (Michał, 2026-12-22); step 1 implemented, points 9–15 accepted [U] (Michał, 2026-12-22); points 3, 4, 6 and 7 also accepted; point 17 accepted and implemented; `<data>` in `<form>` (point 16) withdrawn 2026-12-23.

## Context

A form file describes a template: controls, layout, names, procedures. The program keeps the values in a Go struct,
and on `/play/` they are filled in by the `preview` hooks written in Go in the controls' code. Michał noticed that the
examples show something different from the file: the data is elsewhere and has no notation apart from Go types.

The distinction that came out of this:

1. **data of controls that have a place in the template**: the field `Title`, the date `Due`, the grid `Actions`;
2. **dynamic data without a place in the template**: the set of tiles `<tiles>`, the entries of `<links>`, which the
   program gives in full.

## What a data notation is needed for

- examples that show programmers what the form stores and how;
- programs without a database;
- temporary storage of form state (a draft, returning to work);
- data exchange, should it be needed;
- in general: seeing in one place everything the form needs to be drawn and filled in.

## Decision

1. **[U] The notation is XML**, not JSON, YAML, TOML or INI. Michał's reasons:
   - data is usually written and read by a machine, so convenience of writing by hand is not key;
   - we already check XML with XSD schemas (`xsdcheck`, goxsdgo), and data in high-trust programs is also worth
     checking; there is no need to look for a JSON validator;
   - XML is descriptive: you can see what is what, with nothing left unsaid and no room for own interpretations;
   - the template and the data may some day stand in one file (e.g. in examples, as an option), and a shared notation
     makes that easier.
   In addition: the data schema can be generated from the form, so every value is checked in its own type
   (`xs:date`, `xs:decimal`, values of choice items); the Go standard library reads XML (K8).
2. **[U] Template and data separately.** Data is always a separate file (the `<data>` element in the form file was
   withdrawn, point 16). We do not write values into template attributes (`value`): the fixed element and the entered
   one must be separated, plain to see.
3. **[U] The data does not repeat the template** (Michał, 2026-12-22). The data document knows names and values; it
   takes the kind of control and the value type from the form, the single source of what exists.
4. **[U] Value rules** (Michał, 2026-12-22): amounts and numbers as decimal text with a dot (`1250.00`, ADR 0008); date
   and time in ISO 8601; a choice as the item's `value`, not the caption; an empty value is a missing entry, not zero;
   a grid is rows with column fields, a tree is rows with rows inside; a record choice (`<lookup>`) is a record with
   column fields.

5. **[U] A general element `<value name="…">`** (Michał, 2026-12-22), not an element named like the field
   (`<Title>`). Renaming a field (e.g. `LastName` to `FamilyName`) then changes an attribute value, not the structure
   of the document and its schema; names from foreign databases that are not valid XML element names (spaces, dots, a
   leading digit) are a valid attribute value. The type of every value is checked by XSD 1.1 through conditional type
   assignment (`xs:alternative` with the test `@name = '…'`), which goxsdgo with goxpath3go supports.

6. **[U] The data file is `*.sdata.xml`** (Michał, 2026-12-22). **[U] The namespace covers only the data**: the
   container `<data>` declares it as the default, so `<value>` and what is inside it (`<field>`, `<row>`) belong to it,
   and nothing outside it. The data document is always a separate file (point 16).
   **[U]** (Michał, 2026-12-22) The namespace address: `urn:polestorm:sform:data` (a name, not a network address,
   independent of the domain).
7. **[U] Fields of a grid, a tree and a record choice** (Michał, 2026-12-22) as `<field name="…">`, for the same reason
   as `<value name>`: columns from foreign databases have names that are not XML element names.

8. **[U] First step: the data of the gallery examples in separate `*.sdata.xml` files** (Michał, 2026-12-22), and the
   `/play/` page shows both files: the form and the data, in two editor tabs.

## Implementation, step 1 (2026-12-22, Claude in Michał's absence; points 9–15 accepted the same day)

Decisions taken while writing the code, for review:

9. **[U] The shape of a value without a description in the registry** (accepted by Michał 2026-12-22). It follows from
   the control's field in Go, the same for every control (`sform/data_window.go`), so a new control needs nothing to
   have data:
   - record choice (`<lookup>`): the fields of the chosen record (`<field>`), no entry when nothing was chosen;
   - grid and calendar: rows (`<row>`) with column fields; tree: rows with child rows inside, without a parent field
     (it follows from the nesting), and the record key only when it is a program field, not an internal one;
   - a control with a single value (`Value`, `Values`, `Text`): text or a list of `<item>`;
   - any other (`<tiles>`, `<links>`, `<causes>`, `<progress>`, `<matrix>` …): its fields as `<field>`, named in lower
     case like attributes (`items`, `state`, `problem`); a list of records in a field is `<row>`, a list of texts
     `<item>`, a map (`<checklist>`) fields named by the keys. Example: `<value name="Quality"><field name="items">
     <row>…</row></field></value>`. Longer than for a grid, but with nothing left unsaid: the field name says what it
     is.
   A description in the registry (originally "to be decided") turned out to be unnecessary for reading and writing; it
   will come back when a data schema generated from the form is created (point 15).
10. **[U] Values from the program in the same document** (accepted by Michał 2026-12-22): values in braces and
    `source` lists are also `<value name>`, because the form's names are one set (the parser rejects a collision,
    `sform.name-conflict`). A list is rows with the fields `value`, `caption`, `disabled`, `hint`; the records a
    record choice finds are rows under the name of its source. Search records carry the name of the source
    (`source`), and in a grid column without a source `Tabela.Kolumna` (Table.Column); a record choice without a
    source does not have them in the data, because the chosen record carries its name. `Window.Data` does not return
    them: the program gives them on request, for the entered text, so they cannot be enumerated.
    Thanks to this one file carries everything the form needs to be drawn (the distinction from the context: control
    data and data without a place in the template). A running program gives these values itself, so `Window.LoadData`
    skips them; the preview uses them.
11. **[U] Attribute `at` on `<data>`** (accepted by Michał 2026-12-22): the moment at which the values are current (ISO
    8601). The preview counts due dates (`duedays`) from it and shows the calendar month, so the example looks the same
    every day and does not age (earlier the preview data counted from today). `Window.Data` writes the window's present
    moment; `Window.LoadData` skips `at`, because a running program counts due dates from the real day. The attribute
    is optional: without it the preview counts from the clock.
12. **[U] Empty value** (accepted by Michał 2026-12-22): empty text, false, integer zero, an empty list and nil do not
    go into the notation; an amount of 0 (`Decimal`) is a value and goes in. A missing entry in `LoadData` leaves the
    control as it is; an empty entry (`<value name="X"/>`) empties it. In a preview with data, a control without an
    entry is empty: the example shows exactly what is in the file.
13. **[U] Binary file** (`<file>`, `<files>`, `<viewer>`; accepted by Michał 2026-12-22): the content in base64 at 76
    characters per line (RFC 2045); when reading, whitespace is skipped. Text with line ends is written with ordinary
    line ends, not `&#xA;`.
    **[U] File content at the end of the document** (Michał's variant no. 4 with a reference, 2026-12-22). In the
    place of the file stands an empty element with a reference and a size, the content is in `<content id>` after all
    `<value>`:

    ```xml
    <row><field name="name">sample.pdf</field><field name="data" contentref="c1" size="912"/></row>
    …
    <content id="c1">
      JVBERi0xLjQK…
    </content>
    ```

    Considered: only the start of the content with an ellipsis (the data cannot be reconstructed), the whole in the
    field as before (fields after the file get lost in base64), a separate file for the content (several files have to
    be carried around). The reference keeps the part read by a human compact, and the full data in one file. Details:
    - the name `contentref` (Claude's choice among Michał's proposals: `contentref`, `ref`, `dref`, `contentid`): it
      connects with `<content id>` and is not confused with the form's `refs`;
    - `size` is the number of bytes of the content; when reading it must match (a check for truncated content), and a
      person reading sees the size without expanding the base64;
    - the same content is written once, and all places point to one `<content>`; the numbers `c1`, `c2`… in order of
      first use, so the notation is stable to the byte (in the file preview example 9 KB instead of 15 KB);
    - when reading, the following are errors: a reference without content, content without a reference, `id` twice,
      `contentref` without `size` or the other way round, text in an element with a reference, `<value>` after
      `<content>`, a size that does not match the content;
    - the data schema guards the same: `xs:key` on `<content id>`, `xs:keyref` on `contentref`, the assertion "both or
      neither" on `contentref` and `size`;
    - the document limit (8 MiB) stays, so attachments fit up to about 6 MB in total; for larger files a
      `<content id href="…">` pointing to a file alongside (variant 3) will be useful later, without changing the form
      values.
14. **[U] API** (accepted by Michał 2026-12-22): `ReadData`, `Data.WriteTo` (stable layout: the same values give the
    same bytes), `Window.Data`, `Window.LoadData`, `Preview.Data`; error codes `sform.data`, `sform.data-name`,
    `sform.data-value`, `sform.data-too-big`; a limit of 8 MiB and 32 levels of nesting.

15. **[U] Data schema generated from the form** (accepted by Michał 2026-12-22) (`DataSchema`, `sform dataschema`):
    XSD 1.1 in the data namespace; `<value>` and `<field>` get a type by `@name` through `xs:alternative`, the last
    alternative is `xs:error` (unknown name), `xs:unique` guards the value names. Simple types: `text`, `bool`
    (`true|false`), `integer`, `decimal` (digits with a dot), `moment` (date or date with time, ISO), `binary` (an empty
    element with `contentref` and `size`, both or neither; the content in `<content id>` at the end, `xs:key`/
    `xs:keyref` guard that the reference hits existing content and that the identifier does not repeat; point 13); a
    choice with items in the file narrows the value to them. The types follow from the Go fields just like the notation
    (point 9), so the schema and `Window.Data` say the same; the names of values and fields are compared exactly by the
    schema and by reading data (`Window.LoadData`, `Preview.Data`): a different letter case is the error
    `sform.data-name` (Michał, 2026-12-22: „tak, dokładnie” – "yes, exactly"; earlier reading accepted a difference in
    letter case and the Go field name). A general, fixed schema of the document structure alone turned out to be
    unnecessary: the generated one checks more, and `ReadData` guards the structure anyway. Check: the test
    `TestDataSchema` in the `xsdcheck` module (goxsdgo) on the data of the whole gallery.
    The command `sform data` prints the data made up by the preview (the starting point of a new file), and `sform
    check FORMULARZ DANE` (FORM DATA) checks the data against the form.

## To be decided

16. `<data>` inside `<form>` (points 2 and 6): accepted 2026-12-22 and implemented in b90ccc2, **[U] withdrawn**
    (Michał, 2026-12-23): „wolę w tym miejscu przewidywalność kontra wygodę; każdy format niesie tylko jeden typ
    danych” ("here I prefer predictability over convenience; each format carries only one type of data"). Two ways to
    the same thing are one more place to make decisions, and the gain in convenience is small. Looking at the files,
    you can see at once whether there are values: there is `Okno.sdata.xml` or there is not. The form file is only a
    definition, the values are always in a separate `*.sdata.xml`; with the withdrawal, `Form.Data` and the error
    `sform.conflict` for the pair "`<data>` in the form and a data file" disappear. Requirement DATA-008 removed (we do
    not reuse the number);
17. `preview` hooks for forms without a data file (STUDIO, new forms): **[U] variant C** (Michał, 2026-12-22). Making
    up values stays, but as a generator of a data document: `Preview.SampleData` gives sample data, and `Preview.Run`
    without `Data` first creates it and draws from it, so the preview has one path, always through data. What you see
    is a document that can be saved as the first `*.sdata.xml` (that is what `sform data` does). Rejected: A (no
    change, made-up values as a second, hidden path) and B (no making up: a new form empty, `sform data` without a
    draft). The hooks also still create a field of the right type. The window does not return the records of a record
    choice (`<lookup>`), so they are not in the sample data, and a preview without data takes them from the hook as
    before. Test: `TestPreviewRunsOnSampleData` (DATA-007) on the whole gallery.
