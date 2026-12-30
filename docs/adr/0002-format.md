# 0002 Format: own XML without appearance

Status: **accepted** · 2026-12-14, extended until 2026-12-15 (conversation between the owner and Claude, session "GUI")

Markers: **[U]** agreed with the owner, **[P]** Claude's proposal without explicit confirmation,
**[O]** open. Point numbers are shared by ADR 0002–0006 and come from the original record of the agreements
(`docs/adr/README.md`); a reference to "point 19" means the same in every file.

## Decisions

1. **[U] The format is own XML, not HTML.** An element is a control or a container, an attribute is a property,
   nesting is containment, order is order. The file contains no appearance: sizes, colours, fonts.
2. **[U] Replaceable renderer:** browser, component library (e.g. Fyne), TUI.
   **[P]** The first renderer is HTML in a local window; further ones only when there is a real need.
3. **[U] Format name: StormForm, short sform; files `*.sform.xml`** (e.g. `customer.sform.xml`; owner's decision
   of 2026-12-14). A double extension so that editors see XML; the identity of the format comes from the XML
   namespace and the root element. Rejected: the working name "gfm (GoForm)" (the abbreviation clashes with GitHub
   Flavored Markdown, and the format is not to be permanently tied to Go), `form.xml` (too common, does not point
   to an own format), `gui.xml`, `ui`, `uid`, `cls`, `ximl`, `xlml`, `layout.xml`, `render.xml`, `lay.xml`,
   `frmlay.xml`.
4. **[U] Appearance comes only from the renderer's shared style sheet**, so applications look the same.
   Layout attributes are opt-in and accept only named values from a closed list, never pixels.
5. **[U] No expressions in the file.** An attribute may hold a literal or a name, never a condition or a loop.
   All logic is in Go. Reason: to avoid turning the format into a template language (mustache, XPath in XForms).
