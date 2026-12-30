# 0033 Spell checking

Status: direction accepted (Michał, 2026-12-17: browser variant, opt-in, a switch for the user), details [P]

## Context

Text fields (single- and multi-line, the field with formatting) must underline spelling errors. An own dictionary
(Hunspell in Go, suggestions, underlines drawn on the page) is weeks of work, and the browser does it by itself: Chrome
on Windows with the system dictionary, elsewhere with a downloaded Hunspell dictionary, in the language from the page's
`lang` attribute (`App` sets it).

## Decision

1. **[U] The browser checks spelling.** The library has no dictionary and no suggestions; it only says where to check
   (`spellcheck`).
2. **[U] Opt-in.** Without the attribute the form is not checked (`spellcheck="false"` on `<form>`, fields inherit it).
   Until now the browser checked multi-line fields by itself; now it does so only on request.
3. **[P] Two attributes on `<form>`:** `spelling="true"` turns checking on, `spellingswitch="true"` gives the user a
   switch in the window header ("Sprawdzaj pisownię" – "Check spelling", next to the pin). `spelling` then says what
   the state is before the user chooses anything. Michał proposed the names `checkspelling` and
   `checkspellingswitchvisible`; they were shortened, because `visible` speaks about the look, while the point is
   whether the user can change the setting. One attribute with a list (e.g. `on|off|user-on|user-off`) was rejected:
   two independent yes/no values read more easily, and all four combinations make sense.
4. **[P] A field turns off, not on:** `<edit spelling="false">` (product code, symbol). A field with a format (NIP,
   e-mail, postal code…), a password and search fields (lookup list, grid filter, two panels) are never checked.
5. **[P] The field with formatting has its own switch on the toolbar**, when the form provides a switch. The field's
   choice takes precedence over the choice for the form; a field without its own choice follows the form.
6. **[P] The instance remembers the choice, and with a settings store (`App.Settings`) also the next openings**,
   without the pin: it is a user setting, not a view. The page switches, at once and without redrawing (like tabs,
   ADR 0023); the program only saves. The `spelling` event does not call anything and does not change the page version.
7. **[P] A browser limitation:** after turning off, the underlines disappear at once (the page changes the attribute of
   the field itself, because Chrome does not react to a change on an ancestor). After turning on, Chrome underlines the
   text only when the user changes something in it; the page cannot force this without breaking the undo history.

8. **[U] The finished-text editor (`App.RichText`) has the button but does not underline errors** (state as of
   2026-12-17). The editor inserts every character itself and redraws the paragraph, and Chrome checks only text typed
   through itself. The change was postponed; description in `open-questions.md`.

## What this does not cover

- An own dictionary, a company dictionary (product names, QMS terms) and checking on save on the program side. Should
  they be needed, a Hunspell written from the format description (clean provenance) and a dictionary with a licence to
  check (SJP.PL) are needed.
- Choosing a checking language other than the window language.
