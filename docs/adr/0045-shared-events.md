# 0045 Shared events: `onclick`, `onenter`, `onexit`, `onhover`

Status: accepted [U] · 2026-12-19

## Context

Michał (2026-12-19, through the SLOGIC session): all controls should handle `onclick`, `onhover`, `onenter` and
`onexit`, as far as possible, as in Delphi, where almost every control has OnClick, OnEnter and OnExit. Until now only
the button, the menu item, the toolbar button and the row action reported a click, fields had `onchange`, and the
program did not see the cursor entering and leaving at all. slogic does not declare events in the file (ADR 0041,
decision A), so it takes an element's list of events from `Vocabulary`, and the notation `on click in [Digits].* (b)`
needs to know what lies in which container.

## Decision

1. **[U] Names as in Delphi: `onenter` and `onexit`** (Michał, 2026-12-19), despite `nextonenter` on the grid, where
   "enter" is the key.
2. **[U] `onhover`: one event when the mouse rests on an element for half a second**, once for each mouse entry,
   without an event on leaving (Michał, 2026-12-19, variant A). Few messages; on a touch screen and in the text
   renderer it does not exist.
3. **[U] Containers only `onenter` and `onexit`** (Michał, 2026-12-19): entry when the cursor reaches anything inside,
   exit when it leaves the whole container; moves inside report nothing.
4. Which elements get what (a technical decision of SFORM, `sform/events.go`):
   - an element that can have the cursor (a control with a value, a button, a grid, a tree, a calendar; the same rule
     as `focus` on the form): all four;
   - an element without the cursor (note, progress, history, stages, file viewer): `onclick` and `onhover`;
   - a container (group, tabs and tab, fields, field row, panels, split, buttons): `onenter`, `onexit`;
   - nothing new: an element without the `name` attribute, the form, the menu with its items, the toolbar, the status
     bar and the row action (they have only their own events, like `TMenuItem`), a control in a grid column.
   The element does not list them: the registry adds them, so `Vocabulary`, the schema and the contract take them from
   one place. Grid events do not get a row number.
5. **The page sends an event only when the program listens to it.** The form carries a list (`data-sf-on`: element key
   → events). A Go program listens with an attribute (`onenter="PriceEnter"`, the method is required at start) or, with
   `events="by-name"`, with a method `{Name}Click`, `{Name}Enter`, `{Name}Exit`, `{Name}Hover`, if it has one; its
   absence is not a warning (it does not flood `Warnings`), and a wrong signature is an error, as with a button
   (ADR 0004 point 18). A program without a Go struct (slogic) will give the list at start; this is part of the entry
   point for such programs, which is still to be created.
6. **Order:** a value change arrives before `onexit` (the event carries the current values, and the library calls
   `onchange` before it), the exit before the click of the button that took the cursor, and on a checkbox the change
   before the click. Exits go from the nearest element, entries from the farthest. Entry and exit are counted relative
   to the last control with the cursor in the form: switching to another window or a click on the background is not an
   exit, and replacing an element after the program's response is neither an exit nor an entry.
7. **Click, entry and hover require a visible and available element**; an exit always arrives. `onexit` does not undo
   the exit; the program can bring the cursor back with `SetFocus`, as in Delphi.
8. **The contract gives the container of every control** (`Field.Parent`: the nearest named element above it; empty
   when it stands directly in the form), and `sform contract` writes it as "in Box". From this slogic computes
   `[Container].*`.
