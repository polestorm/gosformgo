# 0006 Graphical designer

Status: **accepted** · 2026-12-14, extended until 2026-12-15 (conversation between the owner and Claude, session "GUI")

Markers: **[U]** agreed with the owner, **[P]** Claude's proposal without explicit confirmation,
**[O]** open. Point numbers are shared by ADR 0002–0006 and come from the original record of the agreements
(`docs/adr/README.md`); a reference to "point 19" means the same in every file.

## Decisions

28. **[U] Own web designer instead of Lazarus** (direction): it shows the same as the HTML renderer, a container
    layout instead of pixels, a palette limited to the supported controls.
29. **[U] Order of work** (Michał's decision of 2026-12-17): first the format, the HTML renderer and event binding
    with hand-written forms; then a few real forms (both steps done); the designer after v0.1.0,
    as a design mode with the same HTML renderer. The designer is an editor of the sform file and keeps comments
    and formatting, so manual work and the designer can be interleaved.
