# 0057 Wizard `<wizard>`: fixed parts and behaviour from the library (survey)

Status: **accepted and implemented** · 2026-12-21, approved by Michał 2026-12-22 (all of it **[U]**, with the
question at Cancel).

## Context

STUDIO is preparing a database import wizard (choosing tables, master-detail, splitting long forms) and asked whether
sform has a wizard with Next/Back steps. It does not: there are tabs (`layout="tabbed"`, ADR 0046), and `<stages>`
only shows the stage. The first proposal: the layout `layout="steps"` on a container. Michał (2026-12-21): let us
think about what a separate wizard would give, what it could have as standard, and what would have to be added;
usually, besides the buttons, there is a header, a description below it, an area for own controls and a footer with
the program name and a link; a wizard would give fixed elements that every wizard shows the same way.

Model: the DevExpress VCL wizard control (`TdxWizardControl`), read only from the vendor's documentation, without
code: a page header (title, description, image), a title bar shared by the pages (Aero style), a watermark at the
side (Wizard 97 style), a button area Back, Next, Cancel, Finish, Help with custom buttons and an information field
(text or link), hidden pages (`PageVisible`), an event before the page change with the possibility of refusal, a
button click event; Finish and Cancel have no default action there, Back and Next do; transitions with animation.

## A separate element instead of a layout

The layout `layout="steps"` gives only switching between children. The header with description, the footer, the
buttons and the wizard events would then have to hang on an ordinary container as attributes that mean nothing in
other layouts. A wizard is a different contract from tabs: it has a current step, an order, checking before moving on
and finishing. A separate element says this directly, and the library draws the fixed parts, so every wizard in every
program looks and works the same. Tabs remain a layout.

```xml
<form name="ImportWizard" caption="Import bazy">
  <wizard name="Import" onstep="StepChanging" onfinish="Finish" oncancel="Cancel" link="{HelpLink}" linkcaption="Pomoc do importu">
    <page name="Source" caption="Źródło" hint="Wskaż skrypt SQL albo połączenie z bazą." icon="data">
      <file name="Script" caption="Skrypt SQL" accept=".sql"/>
    </page>
    <page name="Tables" caption="Tabele" hint="Zaznacz tabele, dla których powstaną okna.">
      <transfer name="Chosen" source="TableNames"/>
    </page>
    <page name="Details" caption="Powiązania" hint="Tabele podrzędne pokażą się pod rekordem nadrzędnym." visible="{HasRelations}">
      …
    </page>
    <page name="Summary" caption="Podsumowanie">
      <note name="Plan"/>
    </page>
  </wizard>
</form>
```

## What the wizard has as standard (library, no program code)

1. **Step header**: title (`caption` of the `<page>` step), description below it (`hint` of the step), icon
   (`icon`), the same layout in every wizard.
2. **Progress**: „Krok 2 z 4” ("Step 2 of 4") and the stage path as in `<stages>` (the same `stageList`); hidden steps
   do not count. A stage can be clicked only backwards (to a step already passed), not forwards.
3. **Step area**: any controls; layout as in every container (ADR 0046).
4. **Footer**: on the left the program name and version (`App.Name`, `App.Version`, as in `<appbar>`) and a link
   (`link`, `linkcaption`; the counterpart of the information field), on the right the buttons Back, Next, Finish
   (on the last step instead of Next), Cancel; Help only with `onhelp`.
5. **Behaviour**:
   - Back is disabled on the first step, Finish appears on the last visible one;
   - Next first checks the fields of the current step (ADR 0019, the same messages as with the default button) and
     only then calls `onstep`; Back does not check, so that one can go back with an erroneous field;
   - Finish checks all visible steps and calls `onfinish`; a field with an error opens its step (like a tab,
     ADR 0023);
   - Cancel, when data has been entered, first asks „Odrzucić wpisane dane?” ("Discard the entered data?") (ADR 0040,
     the default refusal keeps the wizard), then calls `oncancel` and closes the window;
   - Enter is Next or Finish (the default button), Esc is Cancel; after a move the cursor stands in the first field of
     the step;
   - a step with `visible` in braces is skipped in both directions when the program says "no" (e.g. links without
     relations).
6. **Program** (the Go side): `Wizard{Step string; To string; Control}`; before a move `onstep` sees the current step
   and the target (`To`), it can refuse with a message (`UserError`) or redirect (`To` to another step), e.g. skip a
   step based on the chosen tables; after a move the program can fill the next step (the list of tables from the
   script). `Window.Get`/`Set` for a program without a struct (ADR 0047).
7. **Text renderer**: header, „Krok 2 z 4” ("Step 2 of 4"), the step fields, a footer with the buttons on one line.

## What we do not provide (look or program)

- A watermark at the side, a header background image, transition animation, Aero or Wizard 97 style: that is the
  look, chosen by the theme (ADR 0052), not by the form file.
- Custom buttons in the footer: not for now; when needed, as `<button>` in `<wizard>` outside the steps.
- A wizard in a wizard and a wizard next to other controls in a window: no (point "Wizard window").

## Wizard window

**[U] `<wizard>` is the only content of the window** (Michał, 2026-12-21: „jedyna treść okna” – "the only content of
the window"). Nothing else stands in `<form>` outside it (also not `<appbar>` and `<menu>`: a wizard is a task window,
not a program window); the wizard footer is the window footer, and Finish and Cancel return the window result as in
dialog windows (ADR 0022), so `ShowAndWait` gives the wizard result.

**[U] A window "almost full screen"** (Michał, ibid.: „z marginesami, ale w tle może być szaro jak w oknach modalnych
(confirm…)” – "with margins, but the background can be grey as in modal windows (confirm…)"): the wizard stands like a
modal window (`sf-modal`, grey background) in a frame of almost the full width and height of the browser window, with
a margin around it; the footer is stuck to the bottom of the frame, the step area scrolls by itself when the step is
longer than the screen. The width takes the same as `width="full"` in a modal window (ADR 0046 point 13). The text
renderer draws the wizard across the full width of the terminal.

## What has to be added in the core

- checking fields only in the step's subtree (today `validate` covers the whole form or a grid);
- the current step in the window state: the same mechanism as the open tab (`open.go`), so that the wizard returns to
  the step after the page is refreshed;
- shared drawing of the footer with the program name from `<appbar>` (`appbar.go`), without copying;
- the Finish and Cancel buttons as window buttons (modal window result, ADR 0022), so that `ShowAndWait` returns the
  wizard result.

## Link in the footer

**[U] Both, by default the program's link, the wizard attribute replaces it** (Michał, 2026-12-21). The program gives
`App.HelpLink` (address and text, e.g. „Pomoc” – "Help"), which stands in the footer of every wizard next to the
program name and version. A wizard with the attribute `link` (address, fixed or in braces) and `linkcaption` (text)
shows its own link instead of the program's; `linkcaption` alone without `link` changes only the text. Without either,
the footer has no link. The address opens in a new browser tab (in a program window: in the system browser).

## Open questions

1. ~~The only content of the window, or an element next to others?~~ Resolved: the only content, a window almost full
   screen on a grey background (above).
2. ~~Link in the footer: from an attribute or shared?~~ Resolved: both (point "Link in the footer").
3. ~~Progress: always or optional?~~ Resolved: **[U]** always the stage path and „Krok N z M” ("Step N of M"), without
   an attribute (Michał, 2026-12-21: „zgoda” – "agreed"); every wizard shows progress the same way.

## Implementation (2026-12-21)

`wizard.go`, `assets/wizard.css`, example `cmd/sformdemo/gallery/qms-9-wizard.sform.xml` (group „QMS: do
zatwierdzenia” – "QMS: for approval" on `/play/`), requirement CTL-068, tests `TestWizard`, `TestWizardInTheFile`.
Resolutions during implementation (**[U]**, approved by Michał 2026-12-22: „poza tym zgoda” – "otherwise agreed"):

- a step is **`<page>`**, not `<step>`: `<step>` is already a scale step in `<matrix>`; the name as for pages in the
  DevExpress wizard. A step has `name` (a `sform.Panel` field in the program, like a named group), `caption`
  (required), `hint`, `icon`, `visible`, `layout`;
- all steps from the file are on the page, including those the program hides at the moment, and the current one is
  the only one not hidden; a move is a change of the container's visibility, which the core already sends, and the
  fields of hidden steps are neither checked nor changed. Each step carries its own header and footer. The counter,
  the path and the buttons depend on which steps are visible, so the header and footer are **parts**
  (`renderer.part`, key `krok#head`/`krok#foot`): the event server replaces them like leaves when they change, and
  does not touch the step fields. Thanks to this, a step hidden at the first drawing, which the program shows in
  `onstep`, has its header, fields and buttons at once (STUDIO report of 2026-12-21: earlier its section was not on
  the page and the wizard remained an empty frame);
- `Wizard{Step, To}`: `onstep` sees the target step in `To`, can change it or clear it (it stays in place);
- Finish calls `onfinish` and closes the window with the result `finish`, unless after the procedure some field has a
  program message; Cancel calls `oncancel` and closes with the result `cancel`; when the page has sent some change
  (the same marker as for „Od nowa” – "Start over"), it first asks with the text `discard` from the program language,
  without the field „Nie pokazuj więcej” ("Do not show again") (2026-12-22, Michał's request); a wizard in which
  nothing was entered closes without asking;
- the rule "the only content of the window" is general: an element with `window: true` in the registry (child group
  `@window` in `<form>`), the error on the `<form>` line, as in the XSD 1.1 schema;
- Enter and Esc skip buttons in hidden steps and call the element's event when the button has `data-sf-act`
  (`sform.js`); closing the window is the shared `closeWith` with the `result` button (`runtime.go`).
