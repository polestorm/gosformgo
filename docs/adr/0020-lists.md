# 0020 Lists to arrange: `<sortlist>` and `<transfer>`

Status: accepted in part [U], the rest [P] to be confirmed · 2026-12-15

## Context

Michał needs a list whose order the user arranges by dragging, and two panels „Dostępne” ("Available") and „Wybrane”
("Selected"), between which items are moved.

## Decision

1. **[U] Two separate elements:**

   ```xml
   <sortlist name="Columns" label="Kolumny wydruku" onchange="ColumnsChange">
     <item value="no" label="Lp." enabled="false"/>
     <item value="product" label="Towar"/>
   </sortlist>
   <transfer name="Auditors" label="Audytorzy" source="People" ordered="true" required="true"/>
   ```

2. **[P] `sform.SortList` has `Items []Item`**: the items in the current order. At the start these are the `<item>`
   from the file, and the program may write its own. There is no separate source (`source`), because the list
   belongs to the program anyway.
3. **[P] `sform.Transfer` has `Values []string`**: the values of the selected items. All items are given by the file
   or `source`, as in `<choice>`. A value that is not among the items is visible among the selected; nothing
   disappears silently.
4. **[P] `ordered="true"`** allows arranging the order of the selected items. Without it they stand in the order of
   all items. `required="true"` means at least one selected.
5. **[P] Three equal ways**: the mouse (dragging, and in the panels double click), keys (Alt with an arrow
   moves, Enter transfers, Delete removes from the selected, Shift and Ctrl or Cmd select several, a letter searches)
   and buttons. With a finger one drags by the handle, because the rest of the list scrolls.
6. **[P] A disabled item stays in its place**, in the list and in the panel; the others arrange around it.
7. **[P] The program arranges.** The page remembers only the selection. It sends a request with the item values,
   not numbers, so a change of the list by the program in the meantime will not move something else. `onchange`
   only on an actual change.
8. **[U] A search field above „Dostępne” ("Available")** (`filterable="true"`). The page searches, regardless of
   letter case and diacritics; words may be in any order. Typing selects the first matching item, Enter
   transfers it, Esc clears the field. Filtered-out items cannot be transferred.

## What is not there

- searching by the program (`Find`, as in `<lookup>`): all items are on the page, so a list of thousands does not
  fit here;
- dragging between different controls;
- both elements in a grid column.
