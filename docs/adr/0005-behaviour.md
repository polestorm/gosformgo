# 0005 Behaviour: write-back, validation, latency, own script

Status: **accepted** · 2026-12-14, extended until 2026-12-15 (conversation between the owner and Claude, session "GUI")

Markers: **[U]** agreed with the owner, **[P]** Claude's proposal without explicit confirmation,
**[O]** open. Point numbers are shared by ADR 0002–0006 and come from the original record of the agreements
(`docs/adr/README.md`); a reference to "point 19" means the same in every file.

## Decisions

23. **[U] Write-back binding without events.** An editable control hands its value to Go by itself. The `onchange`
    event fires at the same moment, after the value is stored; then the program recomputes the properties in braces.
24. **[U] Two update modes:** `commit` (default: Enter or leaving a text field, immediately for a
    checkbox, a list, a date from the calendar) and `typing` (opt-in: on every change, with a short renderer
    delay; search box, filter). The attribute `update` on `form` as the default, on a control as an exception.
    Models: `UpdateSourceTrigger` in WPF, `incremental` in XForms.
25. **[U] No "on Submit" mode.** A working copy replaces it: values go into the form structure,
    and only the "Save" procedure moves them into the model; "Cancel" discards them.
26. **[U] Validation.** Declarative constraints in sform (`required`, `min`, `max`, `maxlength`, `format`, `mask`)
    are data, not expressions. Their messages come from one catalogue of the library, not from the form.
    Cross-field and business rules are methods in Go returning an error for the field with a given name. No
    `onerror` and no conditions in the file. Go always decides; the renderer may check something earlier for
    convenience.
27. **[U] Response latency.** We do not disable all controls for the time of the response; a lock in the window is
    not a safeguard, Go rejects inadmissible changes. Events of one form are handled in order,
    each with the number of the state it arose on. Only the button that started the action is blocked.
    A busy indicator only after about 0.2–0.3 s. Details will emerge in the work, especially remote work.

27a. **[U] Own page script, no HTMX** (decision of 2026-12-14). The browser renderer refreshes changed
    controls with its own small script (`assets/sform.js`), which draws nothing, it only inserts HTML from Go.
    Reasons: no dependency, rules specific to sform (state number, not replacing the field in which the user
    is typing, Enter on the default button), one source of truth in Go. HTMX may work on the same page outside the
    form; inside the form there are no `hx-*` attributes, because the vocabulary is closed and the state has one
    owner. The way of refreshing is an internal matter of the renderer and does not concern the form file nor the
    procedure code.
