# 0016 Month plan: `<calendar>`

Status: accepted in part [U], the rest [P] to be confirmed · 2026-12-15

## Context

The dates of audits, reviews and calibrations are viewed in a month layout. `<date>` already chooses a single date.

## Decision

1. **[U] `<calendar>` is a month plan**: a grid of days with entries, not a date choice field.

   ```xml
   <calendar name="Plan" caption="Plan audytów" onselect="PlanSelect" ondayopen="AddClick">
     <column field="Kind"/>
     <column field="Unit"/>
   </calendar>
   ```

   ```go
   type PlanEntry struct {
       From  time.Time `sform:"date"`
       Until time.Time `sform:"until"` // optional: the last day
       Kind, Unit string
   }
   Plan sform.Calendar[PlanEntry]
   ```

2. **[P] The program points to the date fields** with tags, like the key in the grid and the tree. An entry with
   `until` is visible on every day of the range. A record without a date is not shown; an end before the start does
   not count.
3. **[P] The text of an entry is the columns** from the file in order, preceded by the time when the date has a time
   other than midnight. Without columns the first field that is not the entry date is visible.
4. **[P] Events.** About an entry, with the number in `Rows`: `onselect`, `onopen` (double click, Enter). About a day
   and a month, without a number: `onday` (another day was pointed), `ondayopen` (double click, Enter on a day;
   usually adds an entry), `onmonth` (the month changed; here the program may load its entries). The day and month
   are in `Plan.Day` and `Plan.Month`. Methods: `Select`, `Current`, `GoTo`, `OnDay`.
5. **[U] The week starts on Monday** (Michał, 2026-12-18), in every language: the same file gives the same layout;
   the grid has as many weeks as needed, together with the days of the neighbouring
   months. Keys: arrows, Home and End (week), PageUp and PageDown (month), Enter, space.
6. **[P] A preview of the file without a program always shows January 2026**, so that the same file gives the same
   HTML (K2).

## What is not there

- a week view and a day view, dragging entries, holidays;
- an entry colour dependent on the state (e.g. overdue): belongs to conditional formatting, postponed;
- collapsing many entries on one day: the day grows with the number of entries.
