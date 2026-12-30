# 0019 Checking values

Status: accepted in part [U], the rest [P] to be confirmed · 2026-12-15

## Context

ADR 0005 point 26 establishes that the library checks the constraints from the form file, and Go decides. Until now
`required` worked only in the grid, `min` and `max` only with the arrows, and formats not at all.

## Decision

1. **[U] We do not block typing.** „526-025-02-74”, „526 025 02 74” and „PL5260250274” mean the same. After leaving
   the field the text gets a uniform notation, and the program gets the value without dashes and spaces:
   `5260250274`.
2. **[U] Formats**: `nip`, `pesel`, `regon`, `iban` (with a check digit; PESEL also with the date of birth), `phone`,
   `postal-code-pl`, `email`. A phone is 7–15 digits, spaces, minuses, brackets and `+` at the start; the program gets
   `+48601234567` or digits only, when the country code was not typed. We add nothing, also not "PL" to an account.
3. **[U] The default button** (`default`) first checks the whole form together with the grids. When something does
   not fit, the procedure does not start, and the cursor goes to the first such field. **The cancel button**
   (`cancel`) always works: it checks nothing and does not commit the row.
4. **[P] The other buttons do not check fields**; as before, only a grid row with an error stops them.
5. **[P] An empty and untouched field has no error** until the default button is clicked. With `update="typing"` the
   error appears only after leaving the field, but disappears at once when the value is already good.
6. **[P] A hidden, disabled and read-only control is not checked**, because the user has no way to correct it.
7. **[P] The message is in `Error` of the same control**, so the `onchange` procedure sees it. The library neither
   replaces nor removes a message of the program. A program that saves the data by itself without the default
   button checks `Error` on its own side.
8. **[P] An invalid value reaches the program as it was typed**; only a number that cannot be read
   keeps the previous value (ADR 0008).
9. **[U] In grid columns** the same attributes work the same way; committing the row checks the required fields.

## What is not there

- `mask` for own codes (`AA-9999`): a separate step;
- landline numbers split by area code, and countries other than Poland (the number stays without spaces);
- checking whether a NIP, an account or an address exists.
