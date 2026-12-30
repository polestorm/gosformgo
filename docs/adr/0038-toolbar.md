# 0038 Toolbar: `<toolbar>`, `<tool>`

Status: accepted · 2026-12-17

## Context

ADR 0004 point 17: the toolbar was to come after the menu. Michał (2026-12-17) asked for it at once, after the menu
(ADR 0037), and settled three questions: icons only, wrapping, only at the top. There are no actions like
`TActionList` (ADR 0004 point 18), so a toolbar button has its own `onclick`, caption and availability.

## Decision

1. **[U] The toolbar is now, before v0.1.0** (Michał's decision of 2026-12-17).
2. **[U] Icons only.** The caption (`caption`) is required, but it is shown as a tooltip (`title`) and read by a screen
   reader (`aria-label`); `icon` is required too. No `ShowCaptions` from Delphi.
3. **[U] A toolbar that is too narrow wraps** to the next row; no "»" button with the rest in a list.
4. **[U] Only at the top of the form**, like the menu: the group `@top` in the registry. The menu and the toolbar stand
   before the rest of the content, each at most once, in any order (usually the menu, then the toolbar).
5. **[P] Syntax like `TToolBar`/`TToolButton`:**

   ```xml
   <toolbar>
     <tool name="ToolSave" icon="save" caption="Zapisz" onclick="SaveClick"/>
     <separator/>
     <tool name="ToolFilter" icon="filter" caption="Filtr" toggle="true" onclick="FilterClick"/>
   </toolbar>
   ```

   Program: `sform.ToolButton` (state like a button, and `Down`). The same command as in the menu calls the same
   procedure.
6. **[P] A toggle button** (`toggle="true"`, like `Style = tbsCheck`): a click changes `Down` before the procedure, and
   the program can set it itself. It requires `name`, because the program holds the state; `down="true"` gives the
   initial state. The page shows it through `aria-pressed`. The core got a general hook `press` (it runs after a click
   on an available element, before `onclick`).
7. **[P] Keyboard as in the ARIA `toolbar` pattern:** the toolbar is one place in the Tab order, left and right arrows
   move over the available buttons (with wrap-around), Home and End jump to the start and the end.
8. **[P] Text:** captions in button brackets (there are no icons in text), a pressed one like the default button, a
   disabled one like a disabled button, groups separated by `│`; a line that is too long wraps as on the page.

## Consequences

- The toolbar has no shortcuts: a shortcut belongs to a menu item (ADR 0037).
- When the same command stands in the menu and on the toolbar, availability is set in both places. If this starts to
  chafe, we return to actions (ADR 0004 point 18).
