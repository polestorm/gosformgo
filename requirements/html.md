# Requirements: HTML renderer

Status: przyjęte

| Id | Requirement |
|---|---|
| HTML-001 | The same file and the same values give the same HTML byte for byte; golden files are in `sform/testdata`, and changing them requires `-update` and a review of the difference (K2). |
| HTML-002 | Without values from the program a preview is produced: everything visible and enabled (ADR 0003 point 6). |
| HTML-003 | Values given by the program under names in braces control visibility and availability. |
| HTML-004 | Every text from the file and from the program is escaped. |
| HTML-005 | The look of the whole program is changed by a theme: the theme's name is an attribute of the page, and the program's stylesheet overrides the variables `--sf-*`; controls do not get theme classes (ADR 0010). |
| HTML-006 | Content outside the view (ADR 0060): every scrolled area of a form has a scrollbar that is always visible where the browser allows it (the description `::-webkit-scrollbar` in the core stylesheet, without `scrollbar-color` and `scrollbar-width`, which in Chrome bring back the overlay scrollbar), and a shadow at the edge beyond which there is more content. `App.SystemScrollbars` leaves the scrollbars to the system (`data-sf-scrollbars="system"` on the page); the shadow stays. |
