# 0008 Decimal number and date on the program side

Status: **accepted** · 2026-12-15 (Michał: „zgoda, typ dziesiętny dla liczb i time.Time dla dat” – "agreed, a decimal
type for numbers and time.Time for dates")

Settles the open question "number and date type on the Go side" (ADR 0003 point 8). Decisions 1 and 2 are the
owner's; the rest are implementation details proposed by Claude (**[P]**).

## Decisions

1. **[U] A number is an own decimal type `sform.Decimal`**, not `float64` and not text: in the family's programs
   numbers are mostly amounts, and `float64` loses the grosze.
2. **[U] A date is `time.Time`**; the zero value means an empty field.
3. **[P] `Decimal`** holds an `int64` coefficient and a number of decimal places (up to 18 significant digits).
   Operations: `Add`, `Sub`, `Mul`, `Quo(e, places)`, `Round(places)`, `Neg`, `Cmp`, `IsZero`, `Sign`, `Float64`,
   `String`; `NewDecimal(1999, 2)` and `ParseDecimal("1 234,50")`. Rounding half away from zero. A result longer
   than 18 digits loses trailing decimal places; a panic occurs only when the integer part does not fit, and on
   division by zero. No dependency: only `math/big` in intermediate computations.
   **Since 2026-12-27 replaced by ADR 0067:** `Decimal` is the type from `godecimalgo`, up to 200 digits, with exact
   multiplication and a rounding mode in `Quo` and `Round`.
4. **[P] `Number`** has `Value Decimal` and `Empty bool`. The field is empty when `Empty` and the value is zero; it is
   enough to set a non-zero value to show it, `Clear()` clears the field, and a plain zero requires `Empty = false`.
5. **[P] Notation on the page:** `decimals` from the file sets the number of places when showing and rounds what the
   user typed; the decimal sign depends on the window language (a comma among others for `pl`), and reading accepts
   a dot, a comma and grouping spaces. When the program accepted a different notation than the one typed
   („1500,5” → „1500,50”), the page gets the field back.
6. **[P] Text that cannot be read as a number:** the value stays the previous one, the `onchange` procedure is not
   called, the field keeps the typed text and gets the library message („Wpisz liczbę” – "Enter a number", the first
   entry of the message catalogue from ADR 0005 point 26). The message disappears after a valid value; the library
   does not touch a message set by the program.
7. **[P] Grid cells:** the row field for `<number>` is `sform.Decimal`, for `<date>` `time.Time`. A cell
   has no "empty" state: zero is shown as zero. Unreadable text in a cell returns to the program's value
   and gets the same message.
8. **[P] A value in braces** for a number may return `sform.Decimal` (or, as before, `float64`, `int`, text).

## What this does not cover

- `min` and `max` are still not checked by the library.
- The window language chose only the decimal sign; the thousands separator came in ADR 0024, the date notation in
  `App.DateFormat`.
- `Decimal` has no language-dependent notation for the program's own texts (`String` gives a dot).
