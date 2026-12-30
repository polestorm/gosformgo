# 0041 Standard actions: `type` on a button

Status: accepted [U] · 2026-12-18

## Context

The SLOGIC session (the scripting language for forms, `goslogicgo`, its ADR 0001 points 36–37) asked for an attribute
by which a button names a standard action, like `type="submit"` in HTML: the file states the intent, and the script
has not a single line about the button. Michał chose the name `type` and wants to „rzeczy popularne uprościć” ("simplify
popular things"; intent instead of code, as in ADR 0040). The SFORM session agreed the actions with SLOGIC
(2026-12-18); Michał confirmed the decisions.

## Decision

1. **[U] `type="…"` on `<button>`, `<menuitem>` and `<tool>`**: the action does not depend on what triggered it.
   A closed list for v0.1.0: `save`, `delete`, `new`, `cancel`, `first`, `prior`, `next`, `last` (later perhaps
   `refresh`). Closing the window stays with `result`.
2. **[U] The name `type`, even though on `<column>` it means the editor kind** (Michał, 2026-12-18): the meaning
   follows from the element, as in HTML (`type` on `<input>` and on `<button>`). XSD 1.0 declares attributes separately
   for each element, so the schema will describe both meanings.
3. **[U] Library rules before the action:** `save` requires a valid form (required fields, limits, formats; like the
   default button), so in the program procedure, e.g. `before save` in slogic, a required field is certainly filled
   in; `cancel` does not validate fields (like `cancel="true"`); `delete`, `new` and navigation do not validate fields,
   and the program decides about unsaved changes. This settles the open question "which button requires a valid form".
4. **[U] `type` and `onclick` on one element is an error** (`sform.conflict`): an action or a procedure. The program
   handles extras (in slogic `before`/`after`). `events="by-name"` skips elements with `type`.
5. **[U] A Go program performs actions with one form method `Action(a sform.Action)`** with the constants
   `ActionSave` etc. A method named after the action (`Save()`) would clash with the button field `Save Button`.
   `Bind` checks the method at start (K3), the contract gives it as `Handler{Name: "Action", Action: true}`, the
   skeleton writes it, the preview records the call with the action name. An action reports a field error like any
   procedure.
6. **[P] Order on a click:** availability of the element, validation of the form (for `save`), the `confirm` question
   (ADR 0040), `press` (toggle button), `Action`, closing the window through `result`.

7. **[U] A standard action gives an icon** (Michał, 2026-12-23: „przyciski w naszych kontrolkach powinny mieć ikony
   i to powinno wychodzić z samego naszego układu sform/slogic … jeśli dziś już buttony mają pewne standardowe typy,
   to można by je wykorzystać” – "buttons in our controls should have icons and this should come from our sform/slogic
   layout itself … if buttons already have certain standard types today, they could be used"; Claude chose the
   assignment of drawings **[P]**). `<button>`, `<menuitem>` and `<tool>` with `type` and without the `icon` attribute
   show the action's icon: `save` a floppy disk, `delete` a bin, `new` a plus, `cancel` a cross, `prior`/`next` arrows
   left and right, `first`/`last` arrows to a bar (two new Lucide drawings), `askagain` a refresh. An own `icon` wins,
   and `icon="none"` (only on a button and a menu item) removes the icon. A button with its own procedure does not get
   a separate meaning attribute: Michał rejected `purpose` („wystarczy icon” – "icon is enough"), because `icon`
   already gives a meaning, not a file. slogic gets the icons from the same file. `<tool>` still requires `icon` (the
   toolbar shows the drawing alone); exempting it when `type` is present is a separate decision.
8. **[U] Buttons that the control draws itself also have an action icon** (Michał, 2026-12-23: „czy przycisk usuń
   w NonconformityForm nie powinien też w standardzie mieć ikony” – "shouldn't the delete button in NonconformityForm
   also have an icon as standard"; Claude chose the list **[P]**). File list: "Usuń" (Delete) a bin, "Dodaj pliki"
   (Add files) upload (`upload`); grid: "Wyczyść filtry" (Clear filters) an eraser (`clear`); progress bar: "Przerwij"
   (Stop) a cross; file viewer: "Otwórz" (Open) and "Pobierz" (Download) their own icons. Without an icon stay the
   buttons with arrows (`‹`, `›`: the character is already a drawing), the calendar's "Dziś" (Today), the image
   viewer's "Pełny rozmiar" (Full size) and "Obróć" (Rotate), the signature and the grid layout buttons, because their
   action has no drawing in the set or an icon would add nothing.

9. **[U] The Esc button has a cross** (Michał, 2026-12-25: „zgoda” – "agreed" to the proposal, after the question
   whether "Anuluj" (Cancel) with `cancel="true"` should not get an icon like "Zapisz" (Save) with `type="save"`).
   `<button cancel="true">` without `icon` and without `type` shows the `cancel` icon, like the safe answer in the
   question window (ADR 0040 point 22); `icon="none"` removes it, and an own `icon` wins. **[P]** Rejected:
   `type="cancel"` setting Esc and the caption by itself, because `type` asks the program for an action (the `Action`
   method), while a window button with `result` only closes it; default captions from `type` are a separate decision.
   Requirement CTL-076, test `TestCancelButtonIcon`.
10. **[U] A button caption does not break by itself, and `|` breaks it on request** (Michał, 2026-12-28: „zabroń
    łamania napisu w przycisku, choć chciałbym też mieć możliwość […] łamania na życzenie użytkownika, np. znak |” –
    "forbid breaking the caption in a button, though I would also like the possibility […] of breaking at the user's
    request, e.g. the character |"). Reason: a button in a narrow row broke its caption and put the icon above it, so
    the buttons of one form had different heights. Now `.sf-button` has `white-space: nowrap`; lack of space moves the
    whole button to the next line. `|` in a `caption` from the file breaks the line (spaces next to it are dropped),
    and the lines stand as a block next to the icon; **[P]** `||` is the character `|` itself, and a caption from the
    program (braces) stays as it is, because a value from data does not control layout. The text renderer joins the
    lines with a space. Applies to `<button>`; menu items and toolbar buttons have their own captions. Requirement
    CTL-079, test `TestButtonCaptionBreaks`.

## Consequences

- slogic will get the action through a future binding API for a target that is not a Go struct (ADR 0036 point 7);
  SLOGIC prefers one entry point of the form instance for events and actions.
- **[U] Events in the file stay for Go programs** (variant A, Michał, 2026-12-18). In a program with slogic the file
  does not declare events (goslogicgo ADR 0001 point 38: `on click in [Calculate]` in the script). The attributes `on…`
  and `events="by-name"` (ADR 0004 point 18) stay in the format, because for a Go program they are a contract checked
  at start. A slogic program will get events (control, event, arguments) through the future entry point for a target
  that is not a Go struct, together with the exposed list of events, properties and actions of every element from the
  registry.
- A `type="cancel"` button is therefore not an Esc button; that is still `cancel="true"`.
