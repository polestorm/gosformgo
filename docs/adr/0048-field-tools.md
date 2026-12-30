# 0048 Field tools: `tools="copy clear"`

Status: accepted [U] · 2026-12-20

## Context

Michał wants a text field with "clear" and "copy to clipboard" buttons that the library handles, with no code in
the program. Options considered (2026-12-20): a new element `<editbutton>` (rejected: an element is a kind of
control, an attribute is an option, and a field with a button is still a text field), two boolean attributes
`copyvalue`/`clearable`, one attribute with a list, a separate syntax for global settings, and buttons always, with
no attribute (they would change the look of every form; new options are opt-in). Michał preferred one attribute with
a list, readable and written once for the whole form. `buttons` names the look, and `actions` clashes with the
program's standard actions (ADR 0041: `type`, the `Action` method, the `"action"` event in ADR 0047), which the
program performs, not the library.

## Decision

1. **[U] Attribute `tools` with a list of space-separated words** (Michał, 2026-12-20). To start, `copy` and
   `clear`; each word at most once, any other word is `sform.bad-value`. An empty list turns the tools off. The list
   is a new kind of attribute value (in the vocabulary the type `names`, in XSD `xs:list`), the same one `var`
   already had.
2. **[U] Inherited downwards (ADR 0034, `down`)**: it is accepted by `<edit>`, every container and `<form>`; the
   nearest value applies, and a list given lower down replaces the higher one completely. `<form tools="copy
   clear">` is enough; the exception is `tools=""` or a shorter list on a group or field. A container's `copyable`
   (ADR 0035) stays and still means "copy this part as text".
3. **[U] The library performs the actions.** `copy` copies the whole field value to the clipboard without selecting
   it and sends nothing to the program; without a clipboard (e.g. `http` from another machine) it selects the value
   so it can be copied with a shortcut. `clear` empties the field like a user who deleted the text: the program gets
   an ordinary change, `onchange` works as always, and the cursor stays in the field. Neither the Go program nor
   slogic needs anything new.
4. **[U] When a field gets tools:** a disabled field gets none; a read-only field gets only `copy`; a password
   (`secret`) gets none, because the page does not know its value; a field with formatting (`format="markdown"`)
   has its own toolbar and does not get them for now. To start, only `<edit>`; `number`, `date` and other fields
   will get the same attribute when needed.
5. **[P] Look in the HTML renderer** (the file does not specify it): icons inside the field at the right edge,
   visible on mouse hover or focus (on a touch screen on focus); the field has room for them from the start, so the
   text does not shift; with an empty value they are not shown. Icons from the meanings `copy` and `delete` (trash
   can; ADR 0018): the `cancel` cross suggests closing (Michał, 2026-12-20). The icons are about 1.5 px smaller than
   regular ones and stand close together; in a single-line field they are vertically centred. CSS classes have the
   prefix `sf-field-tool`, because `sf-tool` belongs to the toolbar (ADR 0038).
   The text renderer does not draw them.
6. **[P] The buttons are not Tab stops**: moving between fields stays the same, and from the keyboard the same
   result comes from selecting and using a shortcut. A screen reader reaches them with its own navigation (they have
   `aria-label`).

## Consequences

`sform/tools.go`, `assets/tools.css`, `assets/tools.js`; a new attribute kind `kindList` in the parser and the
vocabulary; requirement CTL-051; example in gallery `10-edit`.
