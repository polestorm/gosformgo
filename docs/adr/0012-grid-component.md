# 0012 Grid component: notation, contract and stages

Status: **accepted; stage 4a done** · 2026-12-15 (attribute names agreed with Michał; points 2 and 9–15,
proposed by Claude, Michał confirmed on the same day after 4a was done)

Extends ADR 0004 point 19 (the grid is a separate component, columns opt-in) and ADR 0011 points 15–16 (grid state,
pin).

[U] The element was called `<table>`, and the program type `Table[R]`; since 2026-12-19 they are `<grid>` and
`Grid[R]` (ADR 0044).

## Notation in the file

```xml
<grid name="Invoices" sortable="true" pagesize="50" onopen="InvoiceOpen" onselect="InvoiceSelect">
  <column field="Number" label="Numer"/>
  <column field="Issued" label="Data" sorted="desc"/>
  <column field="Gross"  label="Brutto" sortable="false"/>
  <action name="Send" caption="Wyślij" enabled="{CanSend}" onclick="SendClick"/>
</grid>
```

1. **[U] `<grid name="X"/>` without columns** shows all columns of the source in its order (like a `TDBGrid`
   without defined columns). `<column field="…">` chooses a source column; the form decides about presentation,
   the source about data; there is no type in the file. A column that is not in the source is a binding error.
2. **[U] The column title is `label`**, as for fields (text describing a value); `caption` remains for the grid,
   buttons and actions. Without `label` the title is the field name.
3. **[U] `<action>`** is an action on a row, drawn as a button in the row.
4. **[U] Naming rule: a user capability ends in `-able`, the initial state has a separate attribute.** A state
   without the capability is fixed. A capability given on `<grid>` is the default for the columns, and a column may
   switch it off (`…="false"`). No attribute means the default state; there is no `none` value.

   | Level | Capabilities | State |
   |---|---|---|
   | grid and column | `sortable`, `filterable`, `resizable`, `hideable`, `movable`, `editable` | `sorted="asc\|desc"`, `width`, `visible`, `readonly` |
   | grid only | `insertable`, `deletable`, `multiselect`, `dragselect`, `nextonenter` | `pagesize`, `enabled` |

5. **[U] The initial filter is not written in the file** (it would be an expression): the program or the source
   itself sets it. The file holds only `filterable`.
6. **[U] `visible` belongs to the program and the file, hiding by the user is the user's setting.** The user will
   not show a column hidden by the program, even with `hideable`.
7. **[U] (Since 2026-12-18 a case of the general rule from ADR 0043: a capability is fixed unless it stands in `var`
   or in braces.)** `editable`, `insertable`, `deletable` say what the form allows; `readonly` and `enabled` are
   state from the program**, which has the last word (`readonly="{Signed}"`). The program performs adding and
   removing a row (`oninsert`, `ondelete`). The kind of editor follows from the field type; a control in a column is
   written only when it has to be chosen. There is no `focusable`: Tab moves over editable cells, the arrows over
   all of them.
8. **[U] Several columns with `sorted`:** the order of the columns in the file takes precedence.

## Program side

9. **[U] We extend the existing `<grid>` and `sform.Grid[R]`**, instead of writing a second element. In 4a a grid is
   either a browse grid (columns with `field` or without columns) or editable the old way (a control in a column);
   4c joins them.
10. **[U] Files in the package `sform` with the prefix `grid`**, not a separate Go package; splitting it out requires
    a public API for registering elements and may come later without changing the format.
11. **[U] Two sources:** `Rows` in memory (the grid sorts and pages by itself) or `Source func(Query) ([]R, int,
    error)`, which returns one page and the number of all rows. With `Source`, `Rows` holds the current page.
12. **[U] The row key is a field with the tag `sform:"key"`**; after the page is fetched again, the pointer returns to
    the row with the same key. Without a key the pointer disappears after fetching.
13. **[U] Numbered pages** (`pagesize`), not "show more".
14. **[U] Grid and action events get the row number**, like the existing `onchange`: `onopen(row int)`,
    `onselect(row int)`, `onclick(row int)` of an action. `Current()` is the pointed row; `Row()` is the row
    concerned by the action being drawn or performed right now (for `enabled="{CanSend}"` computed separately per
    row).
15. **[U] In-memory sorting compares texts without knowledge of the alphabet** (the standard library has no
    language ordering); whoever needs Polish ordering sorts in the source.

## Stages

| Stage | Scope |
|---|---|
| 4a | browsing: both sources, opt-in columns, format by type, pointer, actions, `onopen`, `onselect`, `pagesize`, `sortable`, `sorted` |
| 4b | `filterable`; settings store; `resizable`, `hideable`, `movable`; pin and default settings (ADR 0011 points 15–16) |
| 4c | editing: `editable`, `insertable`, `deletable`; replaces today's notation with a mandatory control in the column |
| 4d | `multiselect`, summary row, CSV export |

## Addendum 2026-12-15: filter (stage 4b, part one)

16. **[U] Column filter.** `filterable` gives a row of filters below the headers. A column has at most one condition;
    conditions of different columns are joined by "and". The kinds of conditions depend on the field type:

    | field type | conditions |
    |---|---|
    | text | contains, does not contain, equal, different from, starts with, ends with, empty, not empty |
    | number | equal, different from, <, ≤, >, ≥, from–to |
    | date | as number (days count), plus empty and not empty |
    | yes/no | list: all, yes, no |

    We compare text without distinguishing letter case. The condition goes to the program after Enter, leaving the
    field or changing the kind of condition; an empty field removes it. A value that cannot be read gives a message
    at the field, and the previous condition stays. The source gets the conditions in `Query.Filters` with the value
    already in the field type (`string`, `Decimal`, `time.Time`, `bool`) and translates them into a query by itself;
    the grid filters in-memory rows. The program has `SetFilter`, `ClearFilter`, `Filters`.
17. **[U] What we do not carry over from GoGridGo now** (reviewed 2026-12-15, read only): choosing from a list of
    column values with counters (requires a second query from the source, for unique values; a candidate for 4d),
    raw LIKE with the characters `%` and `_` (that is database syntax, not an intent), the filter in the page
    address (the form instance holds the state, ADR 0011) and building SQL (sform does not know the database; the
    source does that).

## Addendum 2026-12-15: column layout and user settings (stage 4b, part two)

18. **[U] The settings store is an interface in `App.Settings`** (Michał's consent of 2026-12-15): `Load(owner, form)`
    and `Save(owner, form, data)`; the data is opaque to the program, empty means "forget". The library
    gives `FileSettings(dir)`: a directory per owner (a hash of their key) and a file per form. Storing in the
    browser rejected: the settings would not follow the user, and the page would decide about the state.
19. **[U] Column layout.** `resizable`: the header edge can be dragged. `hideable` and `movable`: a
    „Kolumny” ("Columns") list above the grid (checkbox and arrows, works from the keyboard), and `movable` also
    dragging a header onto another. The last visible column cannot be hidden. The program still decides about
    `visible`: the user will not show a column it hid. The page script sets the width, because the page does not
    allow styles in attributes (CSP).
20. **[U] What is saved and when.** The layout (order, hidden columns, widths) is saved after every
    change. The view state (order and filter) only with the pin switched on, also after every change, and not on
    closing the form: the result is the same, and it is not lost when the instance expires. The saved data is
    restored through the same checks as page events, so settings from an old version of the form will not do
    anything the current one does not allow. Deviations from ADR 0011 points 15–16, confirmed by Michał on
    2026-12-15: default sorting belongs to the view state (pin), not to the layout; „Ustawienia domyślne” ("Default
    settings") are visible always when there is a pin, not only when something was remembered; the opt-out is the
    form attribute `pin="false"`; the page size is not a user setting.

## Addendum 2026-12-15: editing in the grid (stage 4c)

The contract presented to Michał and accepted on 2026-12-15 („zgoda” – "agreed" – to five decisions: the default
mode, event names, deleting, the old notation, committing in `always` mode).

21. **[U] One grid notation.** A column always points to a row field (`field` is required), and `editable`
    allows changing it. The former notation with a named control in a column (`<column><edit name="Name"/></column>`)
    is removed.
22. **[U] Two modes:** `editing="row"` (default; one row at a time turns into fields, entered through F2,
    double click, Enter or the „Edytuj” ("Edit") button) and `editing="always"` (fields all the time; without
    `sortable`, `filterable` and `pagesize`).
23. **[U] Events as in a Delphi dataset:** `onnewrow(row)`, `onchange(row)`, `onpost(row)`,
    `ondelete(row)`. Committing fails when a required cell is empty or the row has an error after
    `onpost`. [P] `onpost` is called only when the required fields are filled.
24. **[U] Deleting:** without `ondelete` the grid removes the row itself; with `ondelete` the program decides (calls
    `Remove` or not, e.g. after `Ask`).
    A new, uncommitted row disappears without `ondelete`, because the program has not accepted it yet.
    **[U] Undoing a row also with `editing="always"`** (Michał's report of 2026-12-15: there was no way out of a new
    row with an empty required field). A new or changed row has „Zatwierdź” ("Commit") and „Anuluj” ("Cancel")
    instead of „Usuń” ("Delete"); Esc undoes too. [P] After undoing the grid calls `oncancel` (without a row
    number), so that the program can recompute e.g. sums.
    [P] An error in one row does not stop deleting another. Several rows can wait for committing at once,
    and a form button checks them all.
    **[U] Entering editing moves nothing** (Michał, 2026-12-15): columns, rows and buttons stay in
    place. [P] Row buttons are icons with a tooltip, in a fixed place for two: „Edytuj” ("Edit") turns into
    „Zatwierdź” ("Commit"), and „Usuń” ("Delete") into „Anuluj” ("Cancel"); program actions stay buttons with text
    and do not disappear in editing.
    **[U] A yes/no value looks like a checkbox in the cell**, also outside editing; the word „tak” or „nie”
    ("yes" or "no") stays for the screen reader.
    **[U] The date notation in text** (cells, summaries, lists of records; Michał, 2026-12-15) is set by the program:
    `App.DateFormat`, a layout from the package `time`, e.g. `02.01.2006`. [P] Without the setting the window
    language decides, and for languages outside the list the ISO notation. The browser draws the date field in
    editing according to the user's settings, and the page has no influence on it. The format is not in the form
    file, because it is a custom of the whole program.
25. **[U] Committing without a button:** leaving a row and every form button first commit the
    row; when it has an error, the button does not work, and the row stays pointed. The same goes for other events
    of this grid (page, order, filter), except changing the column layout.
26. **[U] `editable` is off by default** (Claude's recommendation after Michał's question, confirmed 2026-12-15):
    plain `<grid name="Lines"/>` works and shows the rows, and a forgotten attribute gives a read-only grid,
    not a grid in which anyone can change the data. This is the same opt-in rule as for `sortable` and `filterable`.
    With `editable="true"` the rest has default values: mode `row`, editors from the field types.
27. **[U] Column editor: notation C** (Michał's decision of 2026-12-15, after comparing three notations). Everything
    stands on the column as attributes, without an element inside:

    ```xml
    <column field="Name" label="Nazwa" required="true"/>
    <column field="Quantity" label="Ilość" type="number" decimals="3" min="0"/>
    <column field="Unit" label="J.m." type="choice" source="Units"/>
    ```

    `type` names the kind of editor (`edit`, `number`, `date`, `check`, `choice`, `lookup`) and is needed only
    when the column has kind-dependent options (`decimals`, `min`, `max`, `maxlength`, `format`, `source`…);
    the parser checks them with the rules of that control, and the skeleton knows the field type. Without `type` the
    editor follows from the field type in the program (text, `Decimal`, date, yes/no; other types are only shown),
    and of the editor options only `required` may be written. An option without the required `type` is a file error
    with a hint about which kind it needs. A list with items in the file has `<item>` directly in the column with
    `type="choice"`.

    Rejected: A (options on the column without `type`: the parser does not know whether `min="0"` is a number or a
    wrong date, and the skeleton does not know the field type) and B (a control without a name inside the column:
    fully checkable even in XSD 1.0, but verbose and with attributes in two places). The known cost of C: the list
    of the column's attributes depends on the value of `type`, which XSD 1.0 cannot express (XSD 1.1 can, through
    `xs:alternative` or `xs:assert`). Today the parser checks the file, not the schema (ADR 0004 point 22 remains a
    proposal); when returning to XSD one must check whether `goxsdgo` supports these constructs.
28. **[P] Remaining implementation details.** (a) A field with the tag `sform:"key"` is not editable.
    (b) A row in editing is visible also when the filter or the page would hide it. (c) Enter and double click
    open the row when the grid has `onopen`, and otherwise start editing; F2 always edits.

## Addendum 2026-12-15: summary and selecting many rows (stage 4d)

Scope of 4d agreed with Michał on 2026-12-15: only these two things, both opt-in. Export to CSV and choosing from a
list of values in the filter are features of result grids; they wait for the trial on ksefbridge.

29. **[U] Summary row:** `summary="sum|count|min|max|avg"` on a column. [P] A grid with rows
    in memory computes the summary by itself from all rows after the filter (not only from the shown page). A grid
    with a source sees one page, so the program gives the values in `Grid.Totals` (field → value). The sum has no
    caption, the other kinds have one („Liczba 5” – "Count 5"). `min` and `max` also work for dates; `sum` and
    `avg` only for numbers. The average has as many places as the column's `decimals`, and without it two.
30. **[U] Selecting many rows:** `multiselect="true"` on a grid adds a column of checkboxes with an
    "all" box in the header. [P] The program reads `Checked() []int` and sets `SetChecked(...)`; a change of the
    selection goes to the program at once (the `select` event), so that buttons with `enabled="{HasChecked}"` react.
    Actions on the selected rows are ordinary form buttons. The selection is independent of the pointed row
    (`Selected`). "All" concerns the rows of the shown page; for a grid with a source the selection disappears after
    changing the page, because row numbers concern one page.
31. **[U] Selecting by dragging:** `dragselect="true"` (only with `multiselect`) allows selecting or deselecting
    several rows by dragging over them with the mouse button pressed, down or up; the first row decides whether it
    selects, and moving the mouse back restores the rows it left. The program gets one event on release.
    We leave touch to scrolling. Model of the behaviour: `PullFocusing` in DevExpress grids.
32. **[U] Enter to the next cell:** `nextonenter="true"` moves with Enter to the next field of the row, and in the
    last one commits the row. [P] When the fields are always open, the cursor then goes to the next row; a row with
    an error does not let it go. Enter on an open list of a choice field still chooses from the list.
33. **[U] "Add" is an icon in the header of the button column**, above the row icons, with a tooltip. [P] The button
    column stands at the right edge when a wide grid has to be scrolled sideways; in a window narrower than 40 rem
    it scrolls with the rest, because it would cover the data.
34. **[P] A cell outside editing shows what its editor shows** (2026-12-15, nonconformity report): a column
    `type="choice"` the label of the item, and `type="date"` the day only. In a grid with rows in memory the filter
    and the order of such a column also concern the labels, also a filter set by the program. A grid with a source
    gets in `Query` the text typed by the user, so the program recognises the labels.
35. **[U] It is visible that columns are hidden** (Michał, 2026-12-16): the scroll bar is sometimes invisible (macOS)
    or far at the bottom. [P] The edge beyond which there are further columns has a shade over its whole height and
    an arrow that scrolls, and in its tooltip lists the hidden columns; when the page scrolls the arrow stays on
    screen. It works without an attribute, the same in `<tree>` and `<calendar>` (`scroll.go`). The scroll position
    stays after the program's response, and „Kolumny” ("Columns") and the page bar do not scroll with the grid.
