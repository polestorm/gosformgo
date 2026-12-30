# 0030 Record history, value changes and signature

Status: direction accepted (Michał, 2026-12-16), details [P]

## Context

A quality record must have a trail: who changed what and when, with the value before and after, and a signature under
a decision. The nonconformity report had a table with three columns and a window with a password, after which no
visible signature remained. The program would have to compare fields itself and translate them into words the user
knows, and the library already has those words.

## Decision: changes

1. **[P] `Window.Snapshot()` remembers the form values, and `Window.Changes(snapshot)` says what changed**: the field
   label, the value before and after, as the user sees them ("Waga: Mała → Duża" – "Severity: Minor → Major"). Program
   values are compared, so a change of the window language or of an item name is not a change.
2. **[P] From multi-line text, a grid, a file list and a checklist only the differing lines remain.** A changed grid
   row is shown as old and new.
3. **[P] A hidden control also counts**, because its value stays in the program. A password is never in the snapshot.

## Decision: history

4. **[P] `<history>` with the field `sform.History`**: an entry has a time, a person, a description, a reason, a
   meaning and a list of changes. The program appends at the end, and the page shows the newest on top, day by day; the
   last 20 are visible, older ones are collapsed.

## Decision: signature

5. **[P] `<signature>` is a place for one signature**: a statement (`meaning`), a person, a position and a time. The
   statement stays in the signature as it was at signing.
6. **[P] The program verifies the person** in the `onsign` procedure, for example with a password window, and calls
   `Sign`. The library first validates the fields, as with the default button; a missing other signature does not get
   in the way.
7. **[P] `covers` lists the parts of the form under which the signature stands.** When their content changes, the
   signature is invalid, the page says what was changed and allows signing again. When the same content returns, it is
   valid again. Without `covers` the signature attests only the statement itself.
8. **[P] A signature will not cover a grid with a source**: the form has only its page, so `Sign` reports an error
   instead of skipping the rest.

## What this does not cover

- An electronic signature in the legal sense and compliance with 21 CFR Part 11. Identity, storage, protection against
  change and a copy of the content belong to the program.
- A handwritten signature on the screen.
- File contents: the name and size are compared. The tree and the month plan are not in the snapshot.
