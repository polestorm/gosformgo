# 0068 A grid whose columns the program gives at run time

Status: **[U] accepted** (Michał, 2026-12-31, three answers „A”: the notation `columns="program"`, no saved column
layout, the limits 500 and 4096). The other points are Claude's proposal **[P]**, accepted by SLOGIC for
goslogicgo. Implemented on 2026-12-31 (`program_grid.go`, `programColumns` in `grid.go`, requirement APP-020).

## Context

On 2026-12-31 Michał decided in goslogicgo (ADR 0001 points 192–200) that a slogic program can browse a database it
does not know: the user picks a table in one grid and another grid shows its rows (`grid [Rows] for
sqlmeta.rows($table);`). The columns of that grid are known only when the program runs, and they change when the
user picks another table. Until now every program grid named its columns in the file (ADR 0047), and a program grid
without columns was an error.

## Decision

1. **[U] Notation:** `<grid name="Rows" columns="program" …/>`. The attribute `columns` takes a named intent value:
   `file` (the default, as until now) or `program`. A program grid without `<column>` and without
   `columns="program"` stays an error, so a forgotten column list is still caught.
2. **[P] Such a grid is read-only.** A `<column>` child, editing (`type`, `editable`, `onadd` and the other row
   editing attributes), lookups and `summary` are an error `sform.conflict`, also as an XSD 1.1 assertion with a case
   in `xsdcheck`. Sorting, column filters and paging work as in a program grid today: sform gives a `Query`, the
   program answers with rows (`GridProgram.Rows`).
3. **[P] Go API:** `Window.SetColumns(grid string, cols []Column) error` with
   `Column{Name, Caption string; Type Type; Width string}`. `Type` is one of `TypeText` … `TypeDateTime`; `Width`
   takes the values of `width` on `<column>`, empty for automatic. A name is any text (a database column with a space
   or Polish letters), unique in the list. `Query.Sort`, `Query.Filters` and `Row.Values` use these names.
   `GridProgram.Columns` gives nothing for such a grid.
4. **[P] `SetColumns` starts again:** sorting, filters, the page and the selection go back to the start, and sform
   asks `Rows` for the first page. No columns (before the first call, or `SetColumns(grid, nil)`) is a valid empty
   grid, and `Rows` is not called.
5. **[U] The user's column layout is not saved** for such a grid (order, widths, hidden columns): one grid shows
   different tables, so after each `SetColumns` the columns are as the program gave them. A layout per table (a
   layout name in `SetColumns`) can be added later without breaking this API.
6. **[P] Row keys.** A row may have no key (an empty `Row.Key`, e.g. a table without a primary key); a key of several
   columns is encoded by the program into one opaque text. Within one page either every row has a key or none has,
   and keys are unique; otherwise `Rows` ends with `sform.bad-value`. Without keys the selection is a position on the
   current page and is dropped when the page is loaded again. The row comes with `onselect` and `onopen` (a click in
   the grid is a shared event without a row); without keys they report an empty key.
7. **[U] Limits:** at most 500 columns in one grid and at most 4096 different lists of column types in one process;
   beyond either, `SetColumns` returns `sform.too-large` (`CodeTooLarge`, the existing code for limits; the proposal said
   `sform.limit`, a code that does not exist) and the grid keeps its columns. Reason: rows are structs made by
   `reflect.StructOf`, and Go never frees those types. The row type depends only on the list of column types (fields
   `C0`, `C1` …, the program's names are mapped at the API boundary), so tables with the same types in the same order
   share one type.
8. **[P] Display.** Many columns scroll sideways in the existing `.sf-scroll-area`; the text renderer as for other
   grids. The window's `.sdata.xml` document has the program's names in `<field name="…">`. The preview gives a few
   sample columns, and the gallery gets an example.

## Consequences

- Built as proposed, with these details: the preview shows five sample columns (`Id`, `Name`, `Amount`, `Created`,
  `Active`); the data schema from the form (`DataSchema`) lets the rows of such a grid have fields of any name with
  a text value; a Go struct with such a grid is a binding error (`App.AddProgram` only); a program grid without
  `<column>` and without `columns="program"` is now reported when the form is added (before, it showed only the
  hidden key); the gallery example is `40-grid-program`.

- About a day of work with tests (schema, races, the event fuzzer with columns replaced).
- The library changes, so `FuzzForm`, `FuzzEvent` and `FuzzData` need 24 core hours again before v0.2.0.
