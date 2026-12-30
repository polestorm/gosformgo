# 0028 Slider and stage progress

Status: direction accepted (Michał, 2026-12-16), details [P]

## Context

A rating in a few levels (risk, effectiveness) and a value on a scale are more convenient on a slider than in a field.
A record in a quality system goes through stages, and a status badge shows only the current one: one cannot see what
has already happened and what remains.

## Decision: slider

1. **[U] The slider is horizontal or vertical, with or without a scale, with numbers or with labels.**
2. **[P] It is a form of two existing controls, not a new element**: `as="slider"` on `<number>` (a scale of numbers)
   and on `<choice>` (named states). The type on the program side, validation and events stay the same.
3. **[P] A number requires `min` and `max`**; `step` is the step (default 1), and `ticks="25"` draws a tick with a
   number every 25. Without `ticks` there is only the line. There are at most 50 ticks, and with more than 11 only the
   ends have numbers.
4. **[P] A choice has from 2 to 12 positions**, each with a name at its tick; the name can be clicked. A position
   disabled in the file is an error. When the program supplies such positions, the control is an ordinary list.
5. **[P] `vertical="true"` sets the slider vertically**, with the start of the scale at the bottom. This is a layout
   decided by the content (level, temperature), so it is in the file.
6. **[U] A slider without a value is empty** (Michał's decision of 2026-12-18, after clarification). An initial value
   from the program stands on the slider, and an untouched slider keeps it. Only a slider that nobody gave a value is
   empty (like an empty edit field): the handle is empty, "nie wybrano" (not selected) stands next to it, the program
   gets an empty field, and `required` requires a move. Otherwise the rating "małe" (small) could get into the record
   without anybody's decision. The first arrow or a click on the start of the scale selects the start. A non-required
   field is cleared by × or Delete.
7. **[P] A value from the program off the step or outside the scale** is shown in words until somebody moves the
   slider.
8. **[P] There is no slider in a grid cell**: there is no room for it in a row.

## Decision: stage progress

9. **[P] `<stages>` with `<item>` positions** or with `source`; on the program side `sform.Stages`. `Value` is the
   current stage: earlier ones are finished, later ones are waiting, and an empty value means that nothing has started.
10. **[P] Only the program changes the stage.** It is not a field or navigation; the transition is made by a form
    button with its own conditions.
11. **[P] The `hint` of a position says who finished the stage and when**, and a disabled position
    (`enabled="false"`, `Item.Disabled`) is a stage skipped in this record.
12. **[P] `tone` gives meaning to the current stage**, from the same list as in `<note>`.
13. **[P] In a narrow window the stages stand one under another.** The state of a stage is also text for a screen
    reader.

## What this does not cover

- A slider with two handles (from–to) and a non-linear scale.
- Parallel stages and returns: the progress is a single line. The record history shows earlier transitions.
