# 0039 Window split `<split>` and status bar `<status>`

Status: accepted in part [U], the rest [P] to be confirmed · 2026-12-17

## Context

ADR 0004 point 17 left `split` and `status` without a decision (panels and messages replaced them). After the menu
(ADR 0037) and the toolbar (ADR 0038) Michał asked for both (2026-12-17), to complete the window vocabulary.

## Decision

1. **[U] Both elements before v0.1.0** (Michał's decision of 2026-12-17).
2. **[P] `<split>`, like `TSplitter`:** exactly two parts side by side (any content elements: group, grid, tree,
   panels) and a boundary between them.

   ```xml
   <split name="Main" first="narrow">
     <tree name="Sections" caption="Ustawienia">…</tree>
     <group caption="Szczegóły">…</group>
   </split>
   ```

   `first="narrow|half|wide"` (30, 50, 70% of the width for the first part) is the starting position, named by intent,
   not by a number. Program: `sform.Panel` (hiding, disabling the whole).
3. **[P] The user moves the boundary:** mouse or keyboard (arrows by 5%, Home and End to the extreme positions; the
   ARIA "window splitter" pattern), within 20–80%, in steps of 5%. The page changes only `data-sf-size`, and the
   stylesheet knows all allowed positions, because the CSP does not allow a style in an attribute.
4. **[P] The instance remembers the boundary position** with the same mechanism as the open tab (ADR 0023, the `open`
   event): it returns after a refresh and after a modal window, and with the pin and a settings store also at the next
   opening. The program does not set it.
5. **[P] In a narrow window** (up to 48rem) the parts stand one under another, without a boundary; when one is hidden,
   the other takes the whole. Text: side by side in the proportion of the boundary, when both fit the minimum panel
   column width.
6. **[P] `<status>`, like `TStatusBar`:** it stands at the very end of the form (the group `@bottom` in the registry,
   symmetric to `@top`; nothing after it, at most once). Inside it `<cell>` fields: with a name (the program sets `Text`
   and `Tone` in `sform.StatusCell`; `text` and `tone` from the file are the initial state) or without a name, with a
   fixed `text`. `tone` takes the meanings of the note (`neutral`, `info`, `success`, `warning`, `danger`).
7. **[P] Look of the status bar:** the first cell takes the remaining space, the others as much as they need, separated
   by a line. With long content the bar sticks to the bottom of the window; with short content it stands below the
   content (not at the bottom of an empty window).
   **[U] Opt-in `anchor="window"`** (Michał's decision of 2026-12-18): the bar belongs to the window and stands at its
   bottom also under short content, as in Delphi (the form then takes at least the height of the window). Text
   unchanged, because there is no window.
   `role="status"`: a screen reader reads the change without moving the cursor. Text: a rule and the cells in one line.

## Consequences

- The core has two general position groups: `@top` (menu, toolbar) and `@bottom` (status bar); it does not name
  elements.
- Horizontal split only. A vertical split (part above part) requires a fixed window height; if it is needed, it will
  come as an option of `<split>`.
