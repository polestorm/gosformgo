# 0060. Content out of view: a steady scrollbar and a shadow at the edge

Date: 2026-12-21. State: accepted [U] (Michał, 2026-12-21).

## Context

Michał made the wizard window smaller: part of the step (the end of the list, the „←” button under „→”) did not fit,
and nothing said so, because macOS (and Chrome after it) hides scrollbars until scrolling. In a program in which
hidden content is a risk, a scrollable area must show it.

The program (server) does not know what fitted: the browser decides that when laying out the page (window size, font,
zoom). Sending this knowledge to the server would make the HTML depend on the window and break K2, so the page itself
gives the sign, in CSS.

## Decision

1. **[U] The scrollbar always visible, globally.** The core stylesheet describes the scrollbar look through
   `::-webkit-scrollbar` for every element of an sform page and for the page itself; Chrome, Edge and Safari then show
   a steady scrollbar in the style's colours. The stylesheet does not use `scrollbar-color` or `scrollbar-width`:
   since version 121 Chrome then ignores `::-webkit-scrollbar` and returns to the overlay scrollbar (guarded by
   `TestSteadyScrollbars`). Firefox on macOS does not allow the scrollbar to be made steady.
2. **[U] Switch `App.SystemScrollbars`**: the page gets `data-sf-scrollbars="system"` and the system draws the
   scrollbars. By default the scrollbars are steady.
3. **[U] A shadow at the edge beyond which there is still content**, in the core's vertically scrolled areas: the
   middle of the wizard, the document, lists (`<sortlist>`, `<transfer>`), the record choice list, the log, writing in
   formatted text.
   - Chrome, Edge, Safari: the shadow lies over the content (sticky `::before` and `::after`), and its visibility is
     driven by a scroll-linked animation (`animation-timeline: scroll()`): the top one appears after the first 2 rem,
     the bottom one disappears in the last 2 rem; an area without scrolling has no timeline, so it has no shadow. A
     sticky element is measured from the edge of the area's inner padding, hence `--sf-scroll-pad`.
   - Other browsers (Firefox): the shadow in the area's background, which a background scrolled together with the
     content covers at the end; fields with their own background at the edge may cover it.
   - The field for writing in formatted text stays with the background shadow, because its `::before` is the hint of
     an empty field.
   - A grid frame scrolled sideways has long had its own shadow and arrows (`scroll.css`).
4. A new scrollable area is added to the list in `sform.css`; when it has a background other than `--sf-surface` or
   an inner padding, it sets `--sf-scroll-bg` and `--sf-scroll-pad`. No new script.

## Checked

Chrome (macOS, overlay scrollbars), the „Import bazy” ("Database import") wizard in a 430 px frame: the scrollbar
visible all the time; the bottom shadow over the lists at the edge; after scrolling to the end only the top shadow.

## Requirement

HTML-006, test `TestSteadyScrollbars`.
