# 0024 Meaning of a number: amount and quantity

Status: direction accepted (Michał, 2026-12-16: the form states the intent, not the look), details [P]

## Context

The sum `156786,55` reads badly, and the number of grosze depended on which number the program supplied. A thousands
separator as a separate attribute would be a description of the look, contrary to ADR 0002.

## Decision

1. **[U] `format` on `<number>` says what the number is**, just like `format="phone"` on `<edit>`. The library chooses
   the notation. There are no attributes such as "separator" or "alignment".
2. **[U] `format="money"`**: two decimal places and a thousands separator. **`format="quantity"`**: a thousands
   separator and as many places as the value has, without trailing zeros. Without `format` there is no separator,
   because the number may be a year or an identifier.
3. **[U] `decimals` remains a fine-tuning**: it is the precision of the data (the entered value is rounded to it), not
   the look. A unit price is `format="money" decimals="4"`.
4. **[P] The same notation everywhere**: field, cell, summary, column filter, message about a limit.
5. **[P] The characters follow the window language.** The space in the notation is non-breaking. When reading, the
   thousands separator of the window language is recognised by the layout of the digits: `1,234` is 1234 in English,
   1,234 in Polish.
6. **[P] `money`, not `currency`**: the attribute does not say which currency it is. `unit` gives it, also `{Name}`, or
   a separate column.

## What this does not cover

- Percentages: it has not been settled whether 23% is 23 or 0.23 in the program.
- List columns in `<lookup>`, `<tree>` columns and `<calendar>` entries: they have no `type`, so they have no meaning
  either.
- Texts composed by the program (`Note.Text`): the library does not yet provide a function that writes a number in a
  human way.
