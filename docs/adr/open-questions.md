# Open questions

State on 2026-12-15. A resolution goes to an ADR, and the entry disappears from here.

## From the agreed decisions

- Value types in Go for `number` (floating point or decimal) and `date`.
- Whether `value="{…}"` on an editable field writes the change back.
- A renderer rule: refreshing the view must not overwrite the field in which the user is typing.
- A way in for controls outside the vocabulary (an insert or a mechanism for own controls).
- Not yet exercised in the examples: file choice, progress bar, tree, messages and modal windows, opening
  a form from a form, tab order, an element for choosing many items (name).
- Naming convention of compound attributes (`maxlength` or `max-length`).
- Loading sform at run time or full code generation.
- **Rebuilding the prototype into controls in separate areas** (point 19a) and a list of named intent values
  (`tone` etc.).
- **Grid component** (point 19): a separate project; scope (editing, browsing, both),
  the fate of the temporary table from the prototype.
- **More controls** (the owner's wish of 2026-12-14, with no deadline: „może przyjść z czasem” – "it may come in time"). The
  prototype's vocabulary covers simple forms; candidates from examples 9.2 and 9.3 are the grid, actions, menu, toolbar,
  status bar and splitter, and further a choice of many items, file choice, progress bar, tree and modal windows.
- **Many forms on a page.** The prototype's script assumes one form on a page and one program per window;
  embedding a form as a fragment of a larger page requires handling many forms and an event address
  that depends on the form.
- The name of the repository and of the library in Go (the implementation of the format); whether it is a project of the go*go family.
- The address of the format's XML namespace.
- **Relation to `gosettingsgo/form` and the planned `golocalguigo`.** `gosettingsgo` has its own HTML form
  built from the settings schema (prefix `gs-`), and ksefbridge its own local window layer. To be decided:
  whether sform should replace them one day, coexist, or share a stylesheet with them. Noticed 2026-12-15 when
  creating the repository; not discussed with the owner.
- **Publication.** The repository is meant for publication (Apache 2.0); when it becomes public has not
  been decided.

- **A package per control or a file per control.** Since 2026-12-15 every element has its own file in the package `sform`
  and an entry in the registry; a test guards the isolation, not the compiler. A separate package per control (`sform/edit`) would give
  isolation enforced by the compiler, but the program would write `edit.Edit` instead of `sform.Edit` and import every
  control separately. Claude's proposal: stay with files, and make a public registration interface only
  for the grid component, which is to be a separate package.

- **Conditional formatting in the grid**: postponed to one of the next versions (Michał's decision of 2026-12-15).
  It is a feature of result tables, and the sform grid is more often editable. Direction noted for later: the program
  gives a row or a cell a meaning from a named list (like `tone="warning"`), and the theme chooses the look;
  we do not write the condition in the file.
- **Procedure drawing a grid cell** (Michał's idea of 2026-12-15, like `OnCustomDrawCell` in Delphi):
  the program turns the value of a cell into something other than text, e.g. a status badge or an SVG image from a number. To be
  decided together with conditional formatting: what the procedure returns (a meaning from a list, ready HTML, SVG),
  how this fits the principle that the theme chooses the look, and how a renderer other than HTML draws it (print).
- **Text that does not point to one record.** After leaving `<lookup>` the previous choice comes back, without a message. Should
  it then say „Wybierz pozycję z listy” ("Choose an item from the list")? One would have to decide when such a message disappears.
- **A list whose items the user arranges** (Michał, 2026-12-15, soon). Claude's proposal: `<sortlist>`
  with a named source of items; the value is the order, the program gets `onchange`. Dragging and a keyboard
  equivalent (Alt+arrows).
- **Moving items between two panels** (Michał, 2026-12-15, soon). Proposal: `<transfer>` with two
  captions, "available" and "selected"; the value is the selected items in order. The same dragging code, plus
  double click and buttons between the panels.
- **Highlighting the active field with a colour** (Michał, 2026-12-15, for later). Direction: a theme variable, e.g.
  `--sf-active`, and one `:focus` rule, without an attribute in the file.
- **Date with time in a grid column** (nonconformity report, 2026-12-15). The column editor knows only the day, because `as`
  on a column allows only `type="number"`. A column without `type` shows the time but does not edit it.
- **Rules between fields** (nonconformity report, 2026-12-15). A message about the whole grid („dodaj co najmniej jedno
  działanie” – "add at least one action") goes to a note above the buttons, because the grid has no place of its own for an error.
- **Default names for other events** in `events="by-name"` (ADR 0004 point 18): today only the click; whether also
  `onchange` → `{Name}Change`, `onselect` → `{Name}Select` and similar.
- **Print renderer.** A second renderer of the same file (HTML for printing or PDF) is assumed in ADR 0002,
  but nobody has written it yet.
- **Buttons with only an icon** (Michał, 2026-12-23, „dodatek ani ważny, ani pilny” – "an addition neither important nor urgent", for later). Buttons that
  have an icon automatically (standard action `type`, ADR 0041 point 7, and buttons drawn by controls, point 8)
  could show the icon alone, e.g. with a mode `icononly` set in the sform file. To be settled: where the
  switch stands (button, button group, form, application), the caption stays as `title` and `aria-label`
  for a screen reader, as on the toolbar, and what the text renderer shows (today the caption in brackets).
- **Reactive diagram** (Michał, 2026-12-24, instead of controls in diagram blocks, ADR 0021 point 9). A click on
  a diagram block calls a program event with the block's name (e.g. `StepClick("Ocena")`), and the program gives the blocks
  a meaning (done, current, overdue), from which the theme takes the colour; editing stays in the fields beside it or
  in a window. Requires block names in the SVG from gomermaidgo; close to `<lifecycle>` and `<stages>`, but for any graph.

## From building the prototype (2026-12-14, 2026-12-15)

- **Fields in a row without a label** (postal code and town) get the row's label for screen readers,
  both the same one. An own, invisible name of the control is needed.
- **Text starting with a brace** cannot be written as a literal; an escape notation is needed.
- **Tabs without a script** work with the mouse and the keyboard, but for screen readers they are a group of radio buttons, not tabs.
- **`value` with `source`** (e.g. `value="PL"`) cannot be checked statically; without a value the drop-down list
  starts with an empty item.
- **XML namespace** is not accepted yet (`xmlns` is reported as an unknown attribute).
- **The line number in an error** points to the end of the opening tag, not its beginning.
- **Restoring the initial state.** „Anuluj” (Cancel) in the demonstration has to restore the values and state of the controls by hand;
  the library should provide a ready "restore the state from the form file".
- **State field and an attribute in braces.** When `visible` is a name in braces in the file, the assignment
  `f.X.Visible = …` in Go is silently ignored. It should be an error or a warning.
- **The grid is sent back whole** after a change in any cell. With a few rows it does not matter;
  with hundreds single rows will have to be sent back.
- **An error in a cell is pointed to by the column name as text** (`SetError(i, "Name", …)`), which the compiler does not
  check; errors are pinned to the row number and are lost when a row is removed.
- **Values with a dot** (`{Selected.Address}`) work only in static rendering, not in binding to the program.
- **Own PDF preview** (ADR 0032): a uniform look in every browser, the number of the page being read and notes would require own
  drawing. To be considered only as a separate module: the page as SVG or an image with an invisible text layer for selecting.
- **Spelling in the formatted-text editor** (ADR 0027 and 0033; postponed by Michał 2026-12-17: „zostaw jak jest, na kiedyś” – "leave it as it is, for some day").
  The editor intercepts every key press and after every change draws the paragraph anew, so Chrome underlines nothing
  in it; the spelling button only toggles the attribute. Solution: the browser inserts ordinary letters, and the editor reads them
  into the model afterwards (as with input methods, `reread`) and leaves a paragraph whose text already matches. Half a day to a day
  of work and a run of the random tests; risk: the cursor, Undo, typing in bold and in a link.
  The second way (Michał, 2026-12-17, „kiedyś, nie pilne” – "some day, not urgent"): own checking with a Hunspell dictionary outside the browser
  and own underlining. The formatted-text editor draws the paragraphs itself, so an underline would simply be another
  mark in the model; the same result in every browser. Conditions: a reader of `.aff`/`.dic` files written from the description
  of the format, without reading other implementations; the licence of the Polish dictionary in `NOTICE`; checking on the
  server side (Go) or a dictionary sent to the page. Estimate of 2026-12-17: 1–2 weeks and more.
  Also in an ordinary field Chrome underlines only after an edit or after the user enters the field, not right after
  switching on (2026-12-17). Tried without effect: focus from the script, returning the focus to the field after a button click
  (worse for Michał), an empty `execCommand` edit. Own checking would remove this difference too.
- ~~**Preview under a public name (STUDIO's report, 2026-12-22).**~~ Resolved: `Preview.Guarded`, preview only
  (Michał, 2026-12-22; ADR 0062).
- ~~**A grid whose columns the program gives at run time**~~ Resolved: ADR 0068 (Michał, 2026-12-31). (SLOGIC's request, 2026-12-31, after Michał's decision in
  goslogicgo ADR 0001 points 192–196: a slogic program browses a database it does not know). Proposal, nothing built;
  it becomes ADR 0068 once Michał decides the three questions at the end. Proposal [P]:
  - notation `<grid name="Rows" columns="program" …/>` (`columns`: `file`, the default, or `program`); such a grid
    has no `<column>`, no editing, lookups or `summary` (`sform.conflict`, with an XSD 1.1 assertion), and is
    read-only; sorting, filters and paging as in a program grid today; a program grid without columns and without
    the attribute stays an error;
  - `Window.SetColumns(grid string, cols []Column) error` with `Column{Name, Caption string; Type Type; Width
    string}`; a name is any text, unique in the list; `Rows` and `Query` use these names; `SetColumns` starts sorting,
    filters, the page and the selection from zero; no columns (before the first call or `nil`) is a valid empty
    grid and `Rows` is not called;
  - row keys: a row may have no key (an empty `Row.Key`, e.g. a table without a primary key); a key of several
    columns is encoded by the program into one opaque text. Within one page either every row has a key or none
    has, and keys are unique (otherwise `sform.bad-value` from `Rows`). Without keys the selection is a position
    on the current page and is dropped when the page is loaded again; a row event (`onselect`, `onopen`; a click
    in the grid is a shared event without a row) reports an empty key;
  - the row type depends only on the list of column types (fields `C0`, `C1`…, names mapped at the API
    boundary), so tables with the same signature share one type; a cache of at most 4096 signatures and at most 500
    columns (`sform.limit` beyond), because Go never frees types made by `reflect.StructOf`;
  - many columns scroll sideways in the existing `.sf-scroll-area`; a gallery example and a preview hook with a
    few sample columns.
  Questions for Michał: (1) `columns="program"` or a separate element; (2) the user's column layout (order,
  widths, hidden) is not saved for such a grid, since one grid shows different tables; (3) the limits 4096 and
  500. About a day of work; FuzzForm, FuzzEvent and FuzzData then need 24 core hours again before v0.2.0.
