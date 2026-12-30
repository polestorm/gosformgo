# 0007 GoGridGo and the sform grid

Status: **accepted** (actual state and proposal) · 2026-12-14

Checked 2026-12-14 (`Projects/controls/gogridgo`, PHP port in `common/phpgrid7`). **It does not integrate** with sform
and is not used in the prototype. It is a different control from `<grid>`:

| | `<grid>` in sform | GoGridGo |
|---|---|---|
| Data | rows in the form structure | SQL query (`database/sql`); data from Go through a temporary table |
| Role | editing a few, a few dozen items | browsing large sets: filters, sorting, paging, export |
| Cells | controls with a value, an error, an event | text, conditional formatting, row actions |
| Refreshing | own sform script, state in Go | HTMX and address parameters |
| Dependencies | none | excelize (export), own CSS and JS, Lucide icons |

The point of contact is a read-only list, as in example 9.3.

**[U] No second control modelled on GoGridGo** (Michał's decision of 2026-12-17; the element was then called
`<table>`, since 2026-12-19 `<grid>`, ADR 0044): browsing is done by `<grid>` in browse mode (ADR 0012:
filter, sorting, paging, summary, selection, user column layout), and GoGridGo stays a separate
project for page programs. What is missing (export, very large sets) we add in `<grid>`, e.g. a source
paged on the program side, rather than by embedding a foreign control.
