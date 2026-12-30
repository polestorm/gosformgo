# 0047 Program without a Go struct: the second binding path

Status: accepted [U] · 2026-12-20 (Michał approved the draft) · steps 1–4 implemented 2026-12-20

## Context

`Bind` binds a form to a Go struct: the struct fields are controls, the methods are procedures, and the start checks
conformity (K3). The main consumer of sform will be slogic (`goslogicgo`), and later *pas; both run in Go, but they do
not compile the program: they interpret it in the running process. The SLOGIC session (2026-12-20) chose this variant
(B) from slogic's ADR 0002: step and memory limits counted by the machine, a core without `os` and `net`, a program
run from a directory of files without the Go compiler. Generated Go code does not give this. Michał: „to rozstrzygnie
SLOGIC i wtedy SFORM dostosujemy” ("SLOGIC will settle this and then we will adapt SFORM"). Waiting for this path are:
the list of listened events (ADR 0045) and column finders without `source` (ADR 0013 point 10).

SLOGIC's answers to SFORM's 16 questions are the basis of the points below; [M] marks Michał's decision.

## Decision (draft)

1. **[U] sform holds the state of the controls** (Michał, 2026-12-20, following the view of SLOGIC and SFORM): the
   values and properties of controls lie in the window instance, like struct fields today; the program reads and
   writes them synchronously (`w.Get`, `w.Set`), also on a window other than the one the current event concerns.
   Writing a property is subject to `var` (ADR 0043). The program keeps on its side only what the control does not have
   (record columns without a field, values from the database, rows waiting to be saved).
2. **One program object per application** (`App`), an interface in Go. Every call gets the window instance (id and form
   name). sform serialises the calls of one window as today; a call in window A that creates or changes window B may
   re-enter the program (create and show of window B) and must not deadlock.
3. **The program gives values in braces** on demand (`Value(window, name)`), because sform files may have them; slogic
   does not use them, so a missing such value is a start error (point 16).
4. **Value types**: text `string`, integer `int64`, decimal number `sform.Decimal` (never through `float64`; access to
   the coefficient and scale or to the canonical text), `bool`, date and date with time `time.Time` (date: a calendar
   day, midnight UTC; date with time: wall-clock time without zone conversion; the contract says which), the empty
   value `nil`. List items: `[]sform.Item`. The file of `<file>` and `<viewer>`: `sform.Attachment`, and `nil` is no
   file (since 2026-12-27, at SLOGIC's request: the type `file` in slogic). `Set` keeps only the name from the name,
   without a path. The file field loads the content from `Load` at once, and the viewer leaves `Load` until the moment
   of opening. `<viewer from>` shows the file chosen by the user, so `Set` gives the error `sform.conflict`. An element
   provides such a value with the hooks `getValue` and `setValue` in the registry; `<files>` does not have them yet.
5. **One event entry point**: `Handle(w, element, event, args) error`. Named arguments: a grid row is a key and a map
   column→value; standard actions (`type="save"` etc., ADR 0041) are the event `action` with the action name, in a grid
   with the grid name and the row key. An assignment from the program does not call `change`, as in Go.
6. **Two kinds of error from `Handle`**: a message for the user (an error type recognised by sform, in slogic the
   statement `fail "…"`), shown as is, without a code; any other error (database, step limit) shown with a code. In
   both cases the window stays.
7. **Saving**: before the `save` action sform validates the fields (ADR 0019), then calls `Handle(action save)`;
   slogic does the "before save" and "after save" events itself. `w.Validate()` gives the same field validation for a
   save called from code.
8. **Windows in two steps**: `Create(form, argument)` performs create synchronously and returns a window not yet
   shown; the program sets its fields (`Set`, the opener's block in slogic); then `Show()` or `ShowModal()`, and only
   then the `show` event arrives. `ShowModal` blocks the call until the window closes and returns the result (the same
   model as in Go). slogic's order (ADR 0001 point 129): the record or `after new`, the opener's block, `on show`, the
   window on the screen.
9. **[U] The window result in its type** (Michał, 2026-12-20, variant A): a value of any type from point 4 or empty,
   without conversion to text; `result="…"` on a button gives text, closing with the cross an empty value.
10. **Grids with a program source**: `Rows(w, grid, Query)` → rows (a key and a map column→value) and the total count;
    `Query` carries sorting and filters as data (column, operator, value in the column type), like `Grid.Source`
    today. The program calls `Refresh(grid)` when its rows change. A grid without a source is not needed.
11. **Editing rows**: insert, change and delete arrive as events with a key and a map of values; the program does the
    saving to the database. The program returns a new row with default values and its own temporary key. After a cell
    change the program may change other cells of this row (`w.SetCell(grid, key, column, value)`). An error from
    `Handle` on delete keeps the row.
12. **Finders**: `Find(w, key, text)` → records with columns from the contract; the key is the name from `source` or
    `<grid>.<field>` (ADR 0013 point 10).
13. **The contract for the program**: fields in file order with the kind, the nearest named ancestor (`Parent`), the
    value type, the `var` list and the element's events; for a grid the columns with types and the lookup columns.
14. **Check at start (K3)**: the program gives the list of listened pairs (element, event), finders, sources and values
    in braces; sform compares them with the file, and a missing or surplus item is a start error, as in `Bind`. The
    page sends only listened events (`data-sf-on`, ADR 0045).

## API draft (a technical decision of SFORM, names to be corrected at implementation)

```go
// Program is a program without a Go struct for each form, such as an interpreter.
type Program interface {
	Listens(form string) []Listen // (element, event) pairs the program handles; checked at start
	Handle(w *Window, element, event string, args Args) error
	Value(w *Window, name string) (any, error)       // a name in braces
	Items(w *Window, source string) ([]Item, error)  // items of a choice
	Rows(w *Window, grid string, q Query) ([]Row, int, error)
	Find(w *Window, key, text string) ([]Row, error) // key: source or <grid>.<field>
}

type Row struct {
	Key    string         // opaque to sform: given by the program, returned unchanged
	Values map[string]any
}

// UserError is a message for the user, shown as it is, without a code.
type UserError struct{ Text string }
```

- `App.AddProgram(p Program, forms ...*Form)` registers forms with one program (point 2).
- `Window` gets: `Get(element, attr) (any, error)`, `Set(element, attr, value) error`,
  `SetCell(grid, key, column, value) error`, `Refresh(grid)`, `Validate() bool`, `Create(form, arg) (*Window, error)`,
  `Show()`, `ShowAndWait() (any, error)`, `CloseWithValue(v any)`. `Get`, `Set`, `SetCell`, `Refresh` and `Create`
  return an error with a code (unknown element, property outside `var`, wrong type); `ShowAndWait` returns an error
  when the window disappeared without the user's decision (end of the program, broken session), so that the program
  can tell this apart from the cross.
- SLOGIC's remarks (2026-12-20): the row key is text opaque to sform (the program composes composite and temporary
  keys); sform hands back the argument of `Create` in the `create` event without looking into it; `Query` carries
  sorting, filters (column, operator, value in the column type) and the page (from, how many) as data, never as
  condition text.
- The value of a lookup field and column is a `Row` (the key and the columns from the contract), like `Lookup.Row` in
  Go: sform draws the chosen record from what it holds, without calling the program. A program that opens a record with
  the key alone sets `Row` itself (e.g. with its finder); there is no separate method `Lookup(key)`.
- Implementation in steps, each with tests and an example: (1) `Program`, window state, `Get`/`Set`, `Handle`,
  listened events, the check at start; (2) windows in two steps and the result in its type; (3) grids: `Rows`, row
  editing, `SetCell`; (4) finders and values in braces.

## Implementation

Step 1 (2026-12-20, `sform/program.go`, requirement APP-011):

- For now `Program` has two methods, `Listens` and `Handle`. `Value`, `Items`, `Rows` and `Find` will come in steps 3
  and 4 as separate interfaces that the program adds when the form needs them; the start checks whether it has them.
  Thanks to this the interface from step 1 does not change, and a program without grids does not write empty methods.
- The window gets a struct composed from the contract (like the preview, ADR 0017), and a listened event gets, in the
  class's copy of the tree, a procedure named `~key~event`; from there the same path as in Go works. The names do not
  reach the page.
- Standard actions always arrive as `action` with the name in `args["action"]` and the button name as the element; the
  program does not need to be asked about them in `Listens`.
- A form event (`create`, `show`) has the form name as the element; `create` carries `args["arg"]`.
- An element without a name to which the file gives a procedure is a start error: the program listens by names.
- A procedure from `events="by-name"` that the program does not listen to is not an error (as in Go: the click calls
  nothing).
- An error from `Handle` during an event goes the way of a procedure error in Go (a message on the page, the window
  stays); `UserError` shows the text alone. An error in `create` stops the opening with the page "Nie można otworzyć
  formularza" ("The form cannot be opened").
- Step 1 rejects at start what a program without a struct cannot provide yet: braces, list sources, grids, lookups,
  trees and calendars.

Step 2 (2026-12-20, requirement APP-012):

- `Window.Create(form, arg) (*Window, error)`, `Show() error`, `ShowAndWait() (any, error)`, `CloseWithValue(v any)`,
  `Validate() bool`. `Show` got an error (a window not from `Create`), so that the program does not guess.
- A modal window returns the result through one channel for Go and for this path (`closing`: a value or "gone").
  `ShowModal` in Go still gives text: a value other than text gives `""`, as abandoning did before.
- The disappearance of a window (expiry, `CloseOwner`) gives in `ShowAndWait` an error with the new code
  `sform.window-gone`.
- `ShowAndWait` may be called only in an event of the window that performed `Create` (in Go: `ShowModal` from a
  procedure).

Step 3 (2026-12-20, `sform/program_grid.go`, requirement APP-013):

- `GridProgram` with two methods: `Columns(form, grid) map[string]Type` and `Rows(w, grid, Query)`. `Columns` is
  needed, because a column without an editor has no type in the file, and alignment, the kind of filter and the number
  notation depend on the type; in Go the struct field gives the type. Types: `TypeText`, `TypeInt`, `TypeDecimal`,
  `TypeBool`, `TypeDate`, `TypeDateTime` (Go: `string`, `int64`, `Decimal`, `bool`, `time.Time`, `time.Time`).
- A row is a struct composed at run time with a hidden key field `Key_` (text, tag `sform:"key"`, so the selection
  returns to the same key after a page is fetched); the grid field is `programGrid`, like the preview grid.
- Row events: `args["row"]` is the key, `args["values"]` a map column→value. The element of a control in a column is
  `Grid.Column`. In `newrow` the key is empty; an empty key in `SetRow`/`SetCell` in a row event points to that event's
  row. `SetRow` also changes the key (a temporary one to one assigned by the database).
- `delete`: no error from `Handle` deletes the row (in Go `Remove` does this in the procedure), an error keeps it.
  `post`: an error interrupts the confirmation, so the row stays in editing, and the message goes to the page.
- A limitation from Go, not a new one: an `int` column without an editor is read-only (the editor follows from the
  field type, and an integer has none); the program gives a column to be changed as `decimal` or with `type="number"`.
- A `type="lookup"` column in a grid will come in step 4 together with the finders; until then adding it is an error.

Step 4 (2026-12-20, `sform/program_find.go`, requirements APP-014 and APP-015):

- Single-method interfaces instead of methods in `Program`: `ValueProgram.Value`, `ItemProgram.Items` and
  `FinderProgram` (`Fields(form, finder) map[string]Type` and `Find(w, finder, text) ([]Row, error)`). `Fields` for the
  same reason as `Columns`: the file does not say what type the record fields are. The field shown after the choice
  must be text.
- Finder: `source`, and without it the name of the lookup field or `Grid.Column` (ADR 0013 point 10). The value of a
  field and a cell is a `Row` or `nil`, like `Lookup.Row` in Go; there is no separate method "record by key" (the point
  about lookups above).
- A finder may return more fields than the list shows: the surplus is skipped (one finder for several lists). A grid
  row from `Rows` must still match exactly.
- `browse="dialog"` does not work yet in a program without a struct (the browse window has the record type from Go);
  the start reports it.
- SLOGIC's requests of 2026-12-20, done under its direction (Michał: SFORM works under SLOGIC's supervision):
  `UserError.Element` (a message at a field or a cell, the cursor there, without a window message; at a field it lasts
  until the user changes the field, at a cell like a library message) and the form event `destroy`, always, without
  `Listens`, sent separately after the event that closed the window (the disappearance happens under the program lock).
- Not changed: a read-only field stays a Tab stop (screen reader and copying the value); a disabled field is not one.

## To be settled

- A Go program (`ShowModal`, `CloseWith`) stays with a text result; only this path gets the type.
- Names of Go types and methods (`Program`, `Window`, `Handle`…) after the points are confirmed.
- Whether `Bind` should become a special case of this path (the struct as one of the programs), so that there is one
  implementation; SFORM's proposal: yes, if it does not change the behaviour of `Bind`.
