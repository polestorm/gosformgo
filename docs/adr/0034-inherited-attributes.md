# 0034 Attributes inherited through containers

Status: direction accepted (Michał, 2026-12-17: „mechanizm, który pozwoli na dziedziczenie w dół; własny parametr
kontrolki wygrywa” – "a mechanism that allows inheritance downwards; the control's own parameter wins"), details [P]

## Context

Disabling or locking a part of the form required an attribute on every control. The notation
`<group enabled="{Production.Enabled}">` is shorter and more readable, and switching a panel by the program
(`Production.Enabled = false`) must act at once on everything that stands in it. The same applies to options that today
are on the form and on the control (`update`).

## Decision

1. **[U] One mechanism in the element vocabulary** (`inherit.go`), not handling of selected attributes. An attribute in
   an element's description has an inheritance mode; every container (`form`, `group`, `tabs`, `tab`, `panels`,
   `fields`, `row`, `buttons`) then accepts
   *(Since ADR 0046, 2026-12-20, the containers are `form`, `group`, `row`, `buttons` and `split`; inherited `fixed`
   and `captions` are added.)*
   this attribute by itself, with the same value rules. The same attribute must have the same rules everywhere (the
   library checks this). An element that does not have the attribute does not accept it and inherits nothing (e.g.
   `update` on `<note>` is still an error).
2. **[U] Mode "down" (options): the nearest declared value wins** – the control's own, then the nearest container's,
   finally the form's. The parser writes it into the elements after checking the file, so the rest of the library reads
   the attribute as always. The first such attribute: `update`.
3. **[P] Mode "lock" (state: `enabled`, `readonly`): a closed container closes everything inside**, also when the
   program closes it through `Panel`, and the control will not open it by itself. The departure from "own wins" is
   deliberate: a control bound to the program always has its own `Enabled = true`, so it would win over the panel and
   disabling the panel would achieve nothing. Delphi works this way too. The control's own state (`Control.Enabled`)
   does not change; after the container opens, the control returns to it. The server does not accept changes or clicks
   in a closed container (K4), because the same function as on the page computes it.
3a. **[U] Read-only protects values, not actions** (Michał, 2026-12-17). Buttons in a read-only group work (save,
   close). Choosing and removing files in `<file>` and `<files>` is disabled, because it changes the field value; a
   file sent anyway is rejected by the server. A disabled group (`enabled="false"`) also disables the buttons.
4. **[P] A value in braces on a container takes precedence over the `Panel` state**, as on every control.
5. **[P] `spelling` stays outside the mechanism**: its value on the form means something different (the state of the
   user switch, ADR 0033) than on a field (turning off). Candidates for later: `required` (problem: a checkbox in a
   group would become required), `spelling="false"` on a container.

## What this does not cover

- The look of a closed container: its content fades, the frame and title stay.
- Inheritance of `visible`: a hidden container hides everything inside anyway.
