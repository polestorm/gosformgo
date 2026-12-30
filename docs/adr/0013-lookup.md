# 0013 Record choice: `<lookup>`

Status: accepted in part [U], the rest [P] to be confirmed · 2026-12-15

## Context

Record-keeping forms (assessment of QMS as a consumer, 2026-12-15) point to another record in almost every record:
a supplier, a device, a person. `<choice>` sends the whole list to the page, which makes no sense with hundreds and
thousands of records. In Delphi `TDBLookupComboBox` does this (`ListSource`, `KeyField`, `ListField`).

## Decision

1. **[U] A separate control `<lookup>`**: a text field with a list of suggestions. The user types, the program
   searches and returns the matching records; the page never gets the whole list.
2. **[U] The file defines the list columns** (Michał's remark: in the extended version more than one value means
   separate columns that can be defined):

   ```xml
   <lookup name="Customer" label="Nabywca" required="true">
     <column field="Name" label="Nazwa"/>
     <column field="NIP" label="NIP"/>
     <column field="City" label="Miasto"/>
   </lookup>
   ```

   A column has only `field` and `label`. Without columns the list shows one field, named by `display`.
3. **[P] On the program side `sform.Lookup[R]`**, where `R` is the record (a structure with a field for each column):
   `Row` (the chosen record), `Chosen` (whether anything was chosen), `Find func(text string) []R`, `Set`, `Clear`.
   The program has the whole chosen record, so no separate "key → name" procedure is needed. Searching is the field
   `Find`, not a name in the file, just like `Grid.Source`.
4. **[P] `display`** names the field shown in the field after the choice; by default the first column.
5. **[U] At most 20 records at once** (Michał's decision of 2026-12-18, together with point 9); further typing narrows
   the rest. The page may choose only a record from the list the program has just shown (a number on the list, not
   a key), so it will not point to a record it has not seen.
6. **[P] Behaviour:** searching 200 ms after the last character; the down arrow opens the list also with an empty
   field; the arrows move over the list, Enter chooses (the only result also without pointing), Esc closes and
   keeps the current choice; leaving an empty field removes the choice. Choosing and removing the choice call
   `onchange`.
   **[U]** (Michał's report of 2026-12-15) Leaving the field with typed text that points to one record (the only
   one found or the only one with exactly that name) chooses it; other text disappears and the previous choice
   returns.
   [P] The arrow in the field shows that it is a choice from a list, and opens it without narrowing.

7. **[U] `<lookup>` as a grid column editor** (2026-12-15), in notation C: `type="lookup"` on the column,
   and the list columns inside:

   ```xml
   <column field="Product" label="Towar" type="lookup" source="FindProducts">
     <column field="Code" label="Kod"/>
     <column field="Name" label="Nazwa"/>
   </column>
   ```

   **[P]** The row field is the whole record (a structure), and the cell shows the result of its `String()` method.
   `source` names the program method `func(text string) []T`; the program start checks its type and the column
   fields.
8. **[P] `source` also works in a standalone `<lookup>`**, instead of assigning `Find`.
9. **[U] Browsing in a window, opt-in `browse="dialog"`** (Michał's proposal, accepted 2026-12-18). The drop-down
   list stays as it is; when the program found more than 20 records, at its end stands „Pokaż wszystkie (N)…”
   ("Show all (N)…").
   **[U]** (Michał, 2026-12-18, changed the same day) The arrow in the field always drops down the list, as in any
   choice field; the window is opened by a separate „…” button next to it (as in Delphi), visible always when the
   field is available for editing, and from the keyboard Ctrl+Enter (on a Mac also ⌘+Enter). The window gets what
   was typed. The window is modal: a browse grid (ADR 0012) with the list columns, sorting, column filters and pages
   of 15 rows, and „Wybierz” ("Choose") and „Anuluj” ("Cancel"); a double click or Enter on a row chooses at once,
   and the choice calls `onchange` like a choice from the list. The window gets everything that `Find` (or `source`)
   returned for the typed text; the page still does not get the whole register, only a page of the grid. There is
   no threshold in the file: the program knows the number of records, not the form.
   [P] Details: the window is a form with `RegisterDialog` (like `Ask`), which the element registers by itself when
   the form is added to `App` (the hook `dialogs` in the registry); a column with a missing record field stops
   `App.Add` (K3). A column caption in braces belongs to the form's program, so in the window the column carries the
   field name. Without `App` (preview, `Bind` alone) the field works as without `browse`. There is no window in a
   grid cell.
   **[U]** (Michał's remarks of 2026-12-18) The window buttons have the icons of the meanings `cancel` and `confirm`.
   An already chosen record is pointed in the window, and the grid opens on its page; a list opened without typing
   also highlights it and scrolls to it (when it is among the first 20). We compare the record as a whole.
   **[U]** (Michał, 2026-12-18) In an optional field with a chosen record the window has „Wyczyść wybór” ("Clear
   choice"): it removes the choice, closes the window and calls `onchange`, like deleting the text in the field. The
   field checks whether it is required at the moment the window opens. The button has the icon of the new meaning
   `clear` (an eraser from Lucide 1.92.0; a bin would mean deleting the record, and the cross belongs to „Anuluj”
   ("Cancel")).
10. **[U] A grid column `type="lookup"` may have no `source`** (Michał, 2026-12-20, at SLOGIC's request after slogic
    ADR 0001 point 117: the list is given by a foreign key from the database schema). The file passes `sform check`;
    the contract lists such a finder with an empty name, with the grid, field and columns. A program in Go has no
    other way than `source`, so the gap is reported by the start (K3, "missing source") instead of the file check
    (K1). A program outside Go will give the finder through an input that does not exist yet (the same one that will
    give the listened events from ADR 0045); the preview substitutes sample records. `source` always names the
    finder, not a table: what stands behind it is decided by the program (slogic builds it from a table).

## What is not there

- a button that opens the pointed record, nor adding a new record from the field;
- a check at start of the field named by `display` when the `Find` field searches and not `source` (a missing field
  gives empty text);
- highlighting in the results of the fragment that matches the typed text.
