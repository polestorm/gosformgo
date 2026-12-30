# 0065 Chart `<chart>`: description in the form, values as in a grid, drawing from the program

Status: **[U] `<chart>` accepted** (Michał, 2026-12-23: „`<chart>` zgoda, chciałbym, żeby też przyjmowało dane
z `*.sdata.xml` (jak pozostałe kontrolki w Studio) i żeby potrafiło to też grid” – "`<chart>` agreed, I would like it
also to accept data from `*.sdata.xml` (like the other controls in Studio) and the grid to be able to do that too");
details below **[P]**. Step 1 implemented 2026-12-23 (Michał: „tak” – "yes" to step 1, `source` later).

## Context

QMS.Studio needs charts in reports and on dashboards: an indicator trend, bars split by period, a control chart with
limits (ADR 0056, "Further"; ADR 0064, "Later: report controls"). A chart only shows data; it is not for entry. The
family has `controls/gochartgo` (Trend, BarsLine, Benford for xml.pro, SVG output), but without a tag and with
dependencies outside the family (`go-analyze/charts`, `freetype`, `x/image`), so the sform core cannot depend on it
(rule "I", ADR 0001 K8).

## Decisions

1. **[U] The `<chart>` element** describes a chart: what to show and from which fields, without the look (colours,
   font size, legend position are given by whoever draws it). **[P]** Attributes:
   - `name`, `caption` as in other controls;
   - `kind` from a named list: `bars` (bars), `line` (line), `trend` (bars with a trend line), `control` (control
     chart: points, centre line and limits);
   - children `<column field caption format decimals>`: the first column gives the labels of the horizontal axis
     (period, date, name), each next one is one series of numbers; `format` and `decimals` as in a grid column
     (ADR 0024);
   - for `kind="control"`: one series and `center`, `lower`, `upper` (fixed or in braces from the program, ADR 0043);
     a point outside the limits is highlighted by itself, from the comparison with them.

   At implementation (step 1), instead of a `category` attribute and `<series>` children there are columns as in
   `<calendar>`: the field name in a column belongs to the row (the same as the parser does for a grid), whereas a
   `category` attribute on `<chart>` would be the name of a form field. For the same reason the `flag` attribute was
   dropped: the limits are enough to mark a point.
2. **[U] Values from `*.sdata.xml`, as in the other controls.** **[P]** The chart value has the same shape as the value
   of `<grid>`: rows `<row>` with fields `<field name>` (ADR 0061). No new notation appears in the data schema,
   `DataSchema` describes the chart as it does a grid, and STUDIO fills it with the same row editor. In the program
   the Go field is a slice of structs (`[]R`), like grid data; the names of the row fields point to the chart columns
   (`sform.Chart[R]`).
3. **[U] The grid can do it too**: Michał meant that `<grid>` accepts values from `*.sdata.xml` (2026-12-23). This has
   worked since step 1 of ADR 0061: the grid value is rows `<row>` with fields, including compound fields (a record
   choice in a column), and the data comes back to the byte (`TestGalleryDataRoundTrip`, examples `40-grid-browse` and
   `41-grid-edit`). The chart gets the same notation, so nothing is added here.
   **[P] To be assessed (Michał: „wart oceny” – "worth assessing"): a chart from grid rows.** `<chart
   source="Invoices">` points to a grid with the `refs`/`refTo` mechanism (like `<viewer>`, ADR 0032). Then the chart
   has no value of its own in the data: one value in `*.sdata.xml` feeds the grid and the chart, so the picture will
   not drift apart from the numbers. The chart takes the rows the grid shows: after the filter, in its order, and a
   change in the grid redraws the chart on the program side. Cost: a dependency between two controls (refresh order;
   a paged grid shows only a page, so the chart would have to take all rows after the filter, and with `Source` from
   a database that means a separate query). Without `source` the program achieves the same by giving the same rows to
   both fields.
4. **[P] The program gives the drawing through the `App.Chart` hook** (`func(ChartSpec) ([]byte, error)`, SVG output),
   like the Markdown converter (ADR 0021). `ChartSpec` carries the kind, title, categories, series with values and
   limits; the caller does not see the form tree. The adapter to gochartgo is a separate opt-in module
   (`gosformgo/chart`), once gochartgo gets a signed tag; the control chart is a new chart on the gochartgo side.
5. **[P] Without the hook the chart shows a table** with the same data (category and series as columns, read-only).
   The text renderer draws it the same way (ADR 0035). So the form works in every program and in the STUDIO preview,
   also without the chart module.
6. **[P] Print** (ADR 0064): the same SVG as on screen, without a separate path.
7. **[P] Preview** (`Preview`, ADR 0017, point 17 of ADR 0061): the `preview` hook makes up a few rows, so
   `Preview.SampleData` gives a chart with data at once, and the gallery gets an example with a `.sdata.xml` file.

## Steps

1. `<chart>` in the core: registry, English description, schema, value as in a grid, fallback table, text renderer,
   gallery example, requirements and tests. **Done 2026-12-23**: `sform/chart.go`, `Chart[R]`, example `44-chart`,
   CTL-069 (`TestChartShowsTable`, `TestChartData`, `TestChartChecks`), rules in the XSD 1.1 schema with cases in
   `xsdcheck`.
2. `source` pointing to a `<grid>`, if Michał accepts it (point 3).
3. The `App.Chart` hook and a simple drawing in `cmd/sformdemo`, so that the chart can be seen on `/play/`.
4. The module `gosformgo/chart` on gochartgo (after a signed gochartgo tag).

## To be decided

1. Whether to accept `source` (point 3, a chart from grid rows).
2. Whether, instead of the fallback table (point 5), the core should have its own simple SVG drawing (bars and line,
   standard library only). That is more code in the core, but the chart is visible everywhere without a module.
3. The `kind` list: whether `bars`, `line`, `trend`, `control` are enough to start.
