# 0021 Markdown in a note

Status: accepted in part [U], the rest [P] to be confirmed · 2026-12-15

## Context

An instruction above a form or the description of a procedure needs lists, emphasis and links. `<note as="document">`
(ADR 0009) shows only plain text. Markdown names the role of the text, not the appearance, so it does not conflict
with ADR 0002.

## Decision

1. **[U] An option of the note, not a new element**: `<note format="markdown">`. It also works with `as="document"`
   (a field with scrolling) and with `tone`, but not with the badge `as="badge"`.
2. **[U] The program plugs in the converter**: `app.Markdown = markdown.Render` (gomdgo). `sform` still uses only
   the standard library (K8), and a program without markdown does not grow. BBCode and an own parser rejected.
3. **[P] A missing converter is an error when adding the form**, so `App.Markdown` is set before it. With `Bind`
   alone and in `sform render` the note shows the source as plain text.
4. **[P] The plugged-in function is responsible for safe HTML**: the result goes to the page unchanged. gomdgo by
   default writes raw HTML out as text and checks addresses. The page policy (`default-src 'self'`) also allows
   neither scripts in the content nor images from foreign servers.
5. **[P] Text from the program** (`Note.Text`) is markdown too. When it contains data typed by the user, their
   characters `*` and `_` will act as emphasis.
6. **[P] A link opens a new tab**, so that the form being filled in does not disappear.
7. **[P] Labels, hints and messages stay plain text.**
8. **[U] Mermaid diagrams through the program's converter** (Michał, 2026-12-23: „Diagramy mermaid tak, mamy nasz
   mermaid (gomermaidgo)” – "Mermaid diagrams yes, we have our own mermaid (gomermaidgo)"). The core gets neither a
   diagram control nor a dependency: a ```` ```mermaid ```` block in a markdown note is drawn by a function the
   program gives to gomdgo (`Config.CodeBlocks`), and that one calls gomermaidgo. The demo does this in
   `cmd/sformdemo/diagram.go` with gomermaidgo v0.3.3 (signed tag) and shows the example „Diagram”. The SVG
   from gomermaidgo has only presentation attributes, so it passes the page CSP unchanged; the background is white,
   because the lines are black, and themes are sometimes dark. A diagram with an error stays code with a message.
   The text renderer shows the source of the diagram.
9. **[U] Diagram alone: `<note format="mermaid">`** (Michał, 2026-12-24: „zrób 1 i 2” – "do 1 and 2", after the
   proposal that a diagram without a markdown wrapper be another value of `format`, not an element `<mermaid>`,
   `<external type>` or `<code syntax>`). **[P]** Details:
   - the content of the note is the source of the diagram; the library strips the file indentation and hands it to
     the program's converter (`App.Markdown`) as a ```` ```mermaid ```` block, with a fence longer than the longest
     run of ` characters in the text. There is no separate diagram hook: a program that draws mermaid blocks in
     markdown draws this format too, and without a converter the form will not pass `App.Add` (as with markdown).
     Text from the program (`Note.Text`) is also a diagram source, so the diagram can change with the data;
   - the file alone without a program and the text renderer show the source;
   - a further diagram language (e.g. PlantUML) is a further value of `format` and a block with that language,
     without changing the core.
   A diagram with controls in its blocks (v2) rejected as contrary to K7 and ADR 0046; instead, to be considered:
   a diagram reacting to a click on a block (open-questions). The preview (`Preview`) does not get a separate field:
   a program previews with a converter by setting `Runtime.Markdown` after `Preview.Run`, as `/play/` does in the
   demo; Studio is to do the same (session STUDIO). Requirement CTL-075, test `TestMermaidNote`, example „Diagram” in
   `/play/`.

## Cost

The smallest program with a form, macOS arm64, `-trimpath -ldflags="-s -w"`, 2026-12-15: 9.2 MB; with gomdgo
0.14 MB more, with gomdgo and gomermaidgo 4.6 MB more.
