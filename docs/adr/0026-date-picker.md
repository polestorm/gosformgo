# 0026 Own date and time picker

Status: direction accepted (Michał, 2026-12-16), details [P]

## Context

The browser draws the date picker: it looks different in each browser and cannot be changed. In Chrome it is not
immediately clear that the columns next to the calendar are hours and minutes and that they scroll.

## Decision

1. **[U] A general component that can replace the browser picker**, not the only option: the user may know the
   standard one. [P] The program turns it on (`App.DatePicker`), because it is look, not form content. It is off by
   default.
2. **[P] The field stays a browser field** (`date`, `time`, `datetime-local`, `month`). One types in it as before, and
   the picker only reads and writes its value. It works the same way in a grid cell and in a column filter.
3. **[U] Clock layout**: hours and minutes start at the height of the weekdays and end at the last row of days; the
   selected value is in the middle; above and below the column there are wide triangles. [P] Further values fade, and
   above the columns stand the captions "godz." and "min".
4. **[P] "Teraz" (Now) in a field with time, "Dziś" (Today) in a field with a date only.** Both select and close the
   picker.
5. **[U] Minutes one by one; `step` changes the resolution** (a divisor of an hour, from 1 to 30). [P] This applies to
   the suggestion: the library does not reject a different minute typed by hand. The browser picker gets the same step.
6. **[P] The program gets one change, after the picker closes.** Esc restores the previous value, a click outside keeps
   the selected one. Days outside `min` and `max` are unavailable.
7. **[P] Keyboard**: Alt and down arrow or F4 opens, arrows move over days and change the hour, PageUp and PageDown
   change the month, Enter selects.
8. **[P] On a touch screen the system picker stays.**

## What this does not cover

- The date notation in the field itself: it still belongs to the browser and its language, not to `App.DateFormat`.
- A first day of the week other than Monday (the same as in `<calendar>`).
