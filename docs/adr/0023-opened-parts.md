# 0023 Open tab and collapsed group

Status: direction accepted (Michał, 2026-12-16; pin according to ADR 0011 point 16 [U]), details [P]

## Context

Only the page knew what was open. A modal window is a separate page (ADR 0010 point 4), so after every `Ask` the form
returned to the first tab and expanded collapsed groups. A refresh did the same.

## Decision

1. **[P] The page switches, the instance remembers.** A click works at once, and the page sends a short `open` event.
   It is not a data change: it does not call procedures and does not change the state number.
2. **[P] One mechanism for all such elements** (`open.go`): an element only states which states are possible
   (`opens`) and in which one a given child is visible (`reveal`). Today `<tabs>` and `<group collapsible>` use it.
3. **[U] The pin carries this state to the next opening** of the form, and "default settings" forget it. [P] As a
   result every form with tabs or a collapsible group gets the pin when the program has a settings store.
4. **[P] The program opens a tab with `SetFocus`** on a control that stands in it. There is no separate method.
5. **[P] `focus` from the file does not pull the user away from their view**: when the control stands in a tab other
   than the selected one, the cursor goes nowhere.
6. **[P] When the open tab disappears, the first visible one opens.**

## Limitation

An element without `name` is remembered by its position in the file. After the form file changes, the pin may open a
different tab than before; `name` prevents this.
