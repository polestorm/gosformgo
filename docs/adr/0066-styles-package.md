# 0066 Styles as a whole in the package `sform/styles`

Status: **[U] accepted** (Michał, 2026-12-25: „moim zdaniem style powinny być jako całość, w jednym miejscu, znaczy
CSS/czcionki i ew. ikony … możemy wszystkie style i ich elementy dołączać np. do naszego runnera” – "in my opinion
styles should be a whole, in one place, meaning CSS/fonts and possibly icons … we can attach all styles and their
elements e.g. to our runner"; then „tak, jeden pakiet sform/styles” – "yes, one package sform/styles"); details below
**[P]**.

## Context

Until 2026-12-25 the colours of the five named styles (`coffee`, `rainy-day`, `storm`, `graphite`, `laboratory`) were
in the core (`sform/assets/themes.css`, ADR 0052), and the fonts that three of them point to were only in the demo
(`cmd/sformdemo/fonts`). A program without the demo therefore got a style without its font, and the font fell back to
the system one. The owner wants further styles (red herring, white elephant, silver lining, blue-sky thinking,
rose-coloured, red tape, smoke and mirrors), also with other fonts and icons.

## Decisions

1. **[U] One package `sform/styles`, a style as a whole.** A style is one entry in `sform/styles/looks.go`: name,
   captions in English and Polish, whether it is dark, fonts from the package and `--sf-*` variables. The fonts are
   stored once in `sform/styles/fonts` (woff2, OFL licences, `SOURCES.tsv` with the address and checksum) and are
   shared by the styles. A program turns them all on with one call `styles.Install(app)`; a preview without `App` gets
   them through `rt.Styles = styles.All()`.
2. **[P] The core has only the basic look**: system (empty name), `light` and `dark`, with no fonts to download. A
   program that does not want styles (e.g. a small service) does not pay for them. The core does not know the package
   (the package depends on the core, not the other way round).
3. **[P] The mechanism in the core: `sform.Style` and `App.Styles`.** `Style{Name, Captions, Dark, CSS, Files}`; the
   page stylesheet is the library stylesheet, then the `CSS` of each style, and finally the program's `App.CSS` (which
   can change them). Every page serves style files under `style/` (e.g. `style/inter-latin.woff2`), so the address in
   the stylesheet is relative and also works under a prefix (the preview in Studio, `/play/run/1/`). Without
   `App.Themes` the user chooses from the built-in looks and all `App.Styles`; the style caption comes from `Captions`
   in the program language. `sform.Themes(lang, styles...)` returns this list with captions. `Runtime.Styles` gets the
   styles from `App` like `Markdown`.
4. **[P] A page gets `@font-face` only for the fonts of its own style**, and the browser downloads a file only when
   the font is used, once (cache for a day). The files do not leave the program (no external address, a test).
5. **[P] Readability is checked by a test**: every style has a contrast according to WCAG 2.2 of at least 4.5:1 for
   text, helper text, error, success, warning and information on the field background, text on the page background
   and text on the accent, and 3:1 for the accent on the field background (`TestContrast`). During the move
   `rainy-day` did not meet this for success (4.46:1): `--sf-ok` changed from `#15803d` to `#14773a`. `rainy-day` also
   got Noto Sans from the package after the system fonts (Optima, Candara), so that a system without them has a font
   from the program.
6. **[P] Seven new styles** (2026-12-25), names from English idioms, the meaning in the colour, fonts from those the
   package already has (no file was downloaded):

   | Name | Polish caption | Idea | Font |
   |---|---|---|---|
   | `red-herring` | Fałszywy trop | silvery scales, red accent | Figtree |
   | `white-elephant` | Biały słoń | ivory, large roundings | Nunito Sans |
   | `silver-lining` | Srebrna podszewka | dark graphite, silver accent | Inter |
   | `blue-sky` | Błękitne myślenie | bright sky, rounded font | Rubik |
   | `rose-coloured` | Różowe okulary | powder pink, gentle contrast | Lato |
   | `red-tape` | Czerwona taśma | official paper, red accent, sharp corners | Public Sans |
   | `smoke-and-mirrors` | Dym i lustra | smoky violet, glossy accent | Source Sans 3 |

   `red-tape` was meant to have a typewriter font; the package has none, and downloading a new font (e.g. Courier
   Prime, OFL) is a separate step.
7. **[P] Style icons: a next step.** An icon set will be part of a style just like the font (Hugeicons Free or
   Phosphor, MIT, surveyed in proxime.chat, `docs/icons_v0_1.md` there), through the existing hook `App.Icons` extended
   with a choice by style. To be decided together with the choice of the set and the assignment of 62 meanings.

## Cost (measurement 2026-12-25)

CSS of twelve styles: about 6 KB. Fonts: 14 families, 30 woff2 files, 1.1 MB (the same ones the demo had; now in every
program that imports `sform/styles`). The core without the package: about 2.7 KB of CSS less than before the change.

## Consequences

- A program that used the names `coffee` … `laboratory` from the core alone must add `styles.Install(app)`; without it
  the name stays a page attribute without rules (the basic look). This concerns `slrun` (goslogicgo, SLOGIC) and
  Studio (gostudiogo, STUDIO): both sessions were sent a message.
- The demo takes the fonts from the package (`styles.Fonts`, `styles.FontFaces`), also for the font comparison page.
- Requirement APP-019, tests in `sform/styles` (`TestFonts`, `TestStyles`, `TestInstall`, `TestContrast`).
