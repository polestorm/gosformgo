# 0040 Confirmation question: `confirm` and `confirmdelete`

Status: accepted [U] · 2026-12-18

## Context

While reviewing ADR 0014 point 6 (the file list deletes without asking) Michał asked whether, instead of a program
procedure (`ondelete` as in the grid), an attribute would not be enough: „chodzi o to, żeby rzeczy popularne
uprościć” ("the point is to simplify popular things"). The question "Are you sure?" before an action is a frequent need
that requires no logic: an intent written in the file replaces code in the program, in Go and in the scripting
language (slogic, ADR 0036 point 15).

## Decision

1. **[U] An attribute with the question text, opt-in** (Michał, 2026-12-18). The name says before which action to ask:
   - `confirm="…"` on what is clicked: `<button>`, `<menuitem>`, `<tool>`; the question comes before the hook `press`
     (toggle button), `onclick` and closing the window through `result`;
   - `confirmdelete="…"` on controls that delete a part of their value: `<files>` (a file) and `<grid>` (a row; only
     with `deletable="true"`). The attribute is attached to the whole control, so the name must say at which action to
     ask (the file list also adds).
2. **[U] The value is the question text** (`confirmdelete="Usunąć ten plik?"`), not `"true"` with a generic "Are you
   sure?": a specific question gets read, a generic one gets confirmed by reflex. Text in braces comes from the
   program, like any caption (e.g. the name of the row being deleted).
3. **[U] The answers "Tak" (Yes) and "Nie" (No) from the program language, default "Nie"**, so that Enter does not
   confirm by reflex. The window is `Ask` (ADR 0022), not a browser window. The library asks before it calls anything
   in the program.
4. **[U] Without `App`** (preview in /play, plain `Bind`) there is no modal window: the action goes ahead without a
   question, as without the attribute.
5. **[P] There is no question about an unconfirmed new grid row**: it disappears without a question, as before without
   `ondelete`.
6. **[U] "Do not show this message again": `confirmskip="true"`, opt-in** (Michał through SLOGIC, 2026-12-21; Claude
   chose the name). The attribute stands next to `confirm`/`confirmdelete` on the same elements and states the intent:
   the user may skip this question in future. Without a question it is an error (`conflict`). The `Ask` window gets a
   checkbox with text from the program language. The name `skippable` was rejected: on a button it would read as "a
   button to be skipped".
7. **[U] Only consent is remembered.** A checked box and "Tak" (Yes) mean that the action goes ahead without a question
   from then on; "Nie" (No) saves nothing, also with a checked box.
8. **[P] The question key: the form, the element name, the kind of question (`confirm`/`confirmdelete`) and the
   notation of the question in the file.** Text in braces is the name of a program field, so consent does not depend on
   what the program inserts (e.g. the row name); a change of fixed text in the file is a different question and is
   asked anew. An element without a name stands under an empty name, so two such elements with the same question in one
   form share consent (it is the same question).
9. **[P] Storage: the owner's application settings** (`App.Settings`, the same entry `~app` as the style, ADR 0052),
   that is, per user, also after a restart. Without `App.Settings` consent lives as long as the program, like the chosen
   style and grid layout (ADR 0012 point 18): the checkbox is always shown when the file allows it.
10. **[P] Bringing questions back: the standard action `type="askagain"`** (ADR 0041) on a button, a menu item or a
    toolbar button, and `App.AskAgain(owner)` and `Window.AskAgain()` in Go. The library performs this action itself:
    the program does not get it in `Action` and does not need that method when the file uses no other actions. It
    restores all skipped questions of the owner at once.
11. **[U] Without `App`** (preview, plain `Bind`, the text renderer of the form) there is no question, so no checkbox
    either; `askagain` does nothing.
12. **[U] Chosen answers** (Michał through SLOGIC, 2026-12-21; Claude chose the notation).
    `confirmanswers="yesno|okcancel"` chooses a pair from the program language: `yesno` (default, "Tak"/"Nie") or
    `okcancel` ("OK"/"Anuluj"). `confirmyes="…"` and `confirmno="…"` give own texts for consent and refusal, each
    separately and also in braces, e.g. `confirmyes="Usuń tabelę"` with the default "Nie". Names from the `confirm…`
    family, because `type` on a button is a standard action (ADR 0041); a word list `buttons="Usuń Anuluj"` was
    rejected, because it cannot carry text with a space, and with two attributes a separate value `custom` is
    unnecessary. Question options without `confirm`/`confirmdelete` are an error, as are two identical fixed texts (the
    answer is the button text).
13. **[U] Refusal stays the default** (point 3), regardless of the texts: Enter does not confirm. `confirmskip`
    remembers only consent.
14. **[P] Answers given in the file belong to the consent key** (point 8): a change of their fixed text asks anew, like
    a change of the question. They join the key only when the file gives them, so consents from before this point stay
    valid.
15. **[U] A question asked by the program: `Window.Confirm(Question) bool`** (Michał through SLOGIC, 2026-12-21: the
    expression `ask` in slogic as a mirror of `confirm`). `Question` has the fields `Text`, `Answers`
    (`yesno`/`okcancel`), `Yes`, `No` and `Skip`; the same rules as the attributes: refusal is the default, only consent
    is remembered, a question with remembered consent gives `true` without a window, without `App` also `true`. The
    caller gives the consent key (`Skip`), because only the caller knows which part of the question is fixed (slogic:
    the window name and the question text from the script without inserted values); the library keeps it with the owner
    next to the consents from files, under a separate prefix, so they do not mix, and `askagain` restores both kinds. A
    struct instead of parameters, because there are several optional fields and more may come.
16. **[U] `askagain` says what it did** (Michał through SLOGIC, 2026-12-21): after restoring the questions a window with
    "OK" and the sentence "Pominięte pytania znów będą zadawane." ("Skipped questions will be asked again."). The
    library has no lighter form (a bubble), and the status bar is only in some windows. `App.AskAgain` and
    `Window.AskAgain` in Go show nothing: the program speaks for itself.
17. **[P] Focus on the default button from the opening of the window** (SLOGIC report, 2026-12-21): Enter right after
    the question was shown did nothing, because the page had no focus. The question window has `focus="A1"` (the
    default answer), so Enter means refusal at once, as in point 3; the reason window has the focus in the reason
    field.
18. **[U] "Do not show again" in a footer below the buttons** (Michał through SLOGIC, 2026-12-21: the text „trochę
    mniejszy i na wysokości przycisków, albo pod poziomą kreską pod przyciskami jako osobny opcjonalny element” – "a bit
    smaller and at the height of the buttons, or below a horizontal line under the buttons as a separate optional
    element"; the SFORM session chose the variant). The checkbox stands after the buttons, in a strip separated by a
    line from the start of the question text to the right edge of the last button (Michał, 2026-12-21: the line shorter
    than the card), with smaller and dimmed text, like the verification checkbox in the Windows task dialog. The
    variant "in the button row" was rejected, because in a narrow window or with long `confirmyes`/`confirmno` it
    would take space from the buttons or wrap above them. Tab reaches the checkbox after the buttons.

19. **[U] Kind, title and one to three buttons** (Michał through SLOGIC, 2026-12-23: the variant „para message + ask”
    – "the message + ask pair"; the SFORM session chose the shape of the API **[P]**). `Question` gets `Title` (window
    title, empty: none), `Kind` (`info`, `warning`, `error`, `question`: a colour from the theme through the note
    meaning and a kind drawing from the icon set; empty or unknown changes nothing; changed in point 21) and `Cancel`
    (own cancel text). `Answers` also has `ok` (one button, text in `Yes`) and `yesnocancel`. The new method
    `Window.Choose(Question) Reply` returns `ReplyYes`, `ReplyNo` or `ReplyCancel`; `Confirm` stays and shows only the
    two pairs. The safe button stands last, is the default (Enter) and is the one that answers Esc: refusal with two,
    cancel with three, OK with a message; an abandoned window gives the same. "Do not show again" works with every set:
    a remembered consent (`Yes`/OK) is `ReplyYes` without a window. Esc now presses the default button also in
    `Window.Ask` and in a confirmation question from the file (before, it did nothing); it is always the safe answer.
    Out of scope: more than three buttons and a non-modal message.
20. **[U] The name of the file being deleted under the question** (Michał, 2026-12-23: „czy nie warto, aby podczas
    usuwania w komunikacie była informacja, o jaki plik chodzi?” – "wouldn't it be worth having, when deleting,
    information in the message about which file it is?"; he chose the variant „zawsze, w osobnym wierszu pod pytaniem”
    – "always, in a separate line under the question"). `confirmdelete` on `<files>` shows under the question text the
    name of the clicked file in bold. The program will not give it, because the question comes before it gets anything,
    and text in braces is a program field, not the file being deleted. The file author adds nothing, so existing forms
    also get the name. The consent key of `confirmskip` (point 8) does not depend on the name: consent applies to the
    list, not to the file. Rejected: a marker in the text (`{.}`), because braces always mean a program field; leaving
    it without the name. The grid (`<grid>`) unchanged: its row does not have one name, and the program can insert it
    in braces (the question asks about the current row).
21. **[U] Every question window has a kind drawing** (Michał, 2026-12-23: „czy okienko pytania ma ikonę? albo inną
    znaczącą? chciałbym, żeby miało. W standardzie” – "does the question window have an icon? or another meaningful
    one? I'd like it to have one. As standard"; Claude chose the assignment of kinds **[P]**). `confirm` from the file is
    a question (`question`, a question mark), `confirmdelete` is a warning (`warning`, a triangle), because nothing in
    the form undoes a deletion. An empty or unknown `Kind` in `Question`, `Window.Ask` and the wizard's question about
    abandoning what was typed: a message with one button is information (`info`), any other window is a question. The
    `askagain` window is information. This changes point 19 ("empty or unknown changes nothing"). The reason window
    (`AskReason`) unchanged: it is a separate form with a field.
22. **[U] The buttons of the question window have icons according to the role of the answer** (Michał, 2026-12-23,
    together with ADR 0041 point 7; Claude chose the assignment **[P]**). Consent: a confirmation mark, with
    `confirmdelete` a bin; refusal a cross; cancel with three answers a "back" arrow (`undo`), so that two crosses do
    not stand together; the "OK" of a message a confirmation mark. The library knows the role, so the icon does not
    depend on the text or the language (also with `confirmyes="Usuń dowód"`). `Window.Ask` with own answers does not
    know roles: only a plain "OK" has an icon.
23. **[U] Copying the content of the question window** (Michał, 2026-12-23: „każdy komunikat mógłby mieć mały
    przycisk w górnym prawym rogu pozwalający na skopiowanie jego treści do schowka … można użyć naszego kopiowania …
    do wersji ASCII/Unicode” – "every message could have a small button in the top right corner allowing its content to
    be copied to the clipboard … our copying … to the ASCII/Unicode version could be used"; the variant „w każdym oknie”
    – "in every window"). The question window has `copyable="true"` (ADR 0035 point 10): a button in the top right
    corner copies the title, the question, the file name and the button texts as text, like Ctrl+C in a Windows message
    box. The hidden "Do not show again" checkbox does not go into the copy.
24. **[U] One question call in the program: `Window.Ask(Question) Response`** (Michał, 2026-12-23: „nie podoba mi
    się, że programista musi znać wiele funkcji aby zadać pytanie w kodzie … to powinna być jedna komenda z opcjami” –
    "I don't like that the programmer has to know many functions to ask a question in code … it should be one command
    with options"; confirmed „tak” – "yes" to the proposal). It replaces `Window.Ask(text, answers…)`,
    `Window.Confirm` (point 15), `Window.Choose` (point 19) and `Window.AskReason` (ADR 0022 point 6); these disappear,
    because the library has no release yet. The look and the window stay (the question form, the reason window as a
    separate form with a field). Options in `Question`: the set `Answers` with own `Yes`, `No`, `Cancel`; own answers
    `Choices` (up to four, in the given order); a reason field `Reason`; `Title`, `Kind`, `Skip` as before. The result
    `Response`: `Reply` (consent, refusal, cancel), `Choice` (the text of the chosen answer with `Choices`), `Reason`.
    **[P]** Implementation details:
    - the safe answer always stands last and is under Esc, also with `Choices` (the last one in the list; `Reply` is
      then refusal, with any other one consent). The trap of the old `Ask` disappears, in which the first given answer
      stood under Esc (the demo asked "Usuń" (Delete) / "Zostaw" (Keep) and Esc deleted the invoice; point 19 wrongly
      said that it is always the safe answer);
    - with `Reason` Enter gives "OK" only with a typed reason, and Esc "Anuluj" (Cancel); the reason window gets a
      title, a kind and button icons like the question window;
    - `Skip` works only with `Answers`; `Skip` with `Choices` or `Reason`, and `Choices` with `Reason`, are a
      programmer error (`panic`), as are more than four answers;
    - without `App` there is no window: consent, with `Choices` the first answer.
    Criterion for the programmer: a question about one action from the file is the attribute `confirm` or
    `confirmdelete` (no code); every question in code is `Window.Ask`; a window that asks for more than a reason (a
    field, a choice, a password) is the program's own form (`RegisterDialog`, `ShowModal`). Slogic unchanged: its `ask`
    and `message` (ADR 0001 slogic) call the same `Window.Ask`. Requirements CTL-058, CTL-070, APP-010, test
    `TestWindowAsk`.
25. **[U] A delete question from the program: `Kind: "delete"` and `Subject`** (Michał, 2026-12-24: „zrób Kind delete
    z Subject i domyślnymi tekstami” – "make Kind delete with Subject and default texts"; reason: deleting will be
    frequent, so a question about it must be one short call, and the window must look the same as with
    `confirmdelete`). Until now a delete question from code had a consent check mark at "Usuń" (Delete), because only
    `confirmdelete` in the file gave the bin. **[P]** Details:
    - `delete` looks like `warning` (point 21), consent has a bin; `confirmdelete` in the file is the same kind, so both
      windows are identical, and the hidden consent icon in the library disappears;
    - what the program did not give, the library fills in in its language: the question "Czy usunąć?" ("Delete?",
      `delete-question`), and with the set `yesno` (the default) and with `Reason` the captions "Usuń" (Delete) and
      "Zostaw" (Keep) (`delete-yes`, `delete-no`); another chosen set, e.g. `okcancel`, keeps its captions. This also
      changes `confirmdelete` without `confirmyes`/`confirmno`: instead of "Tak" and "Nie" it shows "Usuń" and
      "Zostaw";
    - `Subject` is a separate line under the question with what the question concerns (e.g. "Faktura FV/032"), already
      known from `confirmdelete` on the file list (point 20), now available in code, also with `Choices` and `Reason`.
      The thing is not glued into the sentence, because the library does not know inflection („fakturę”, „plik”,
      „klienta”): a general question with the thing below it is correct in every language, and whoever wants a full
      sentence gives `Text`.
    Example: `w.Ask(sform.Question{Kind: "delete", Subject: "Faktura " + nr})`. Slogic may later get `ask delete …`
    (a SLOGIC decision). Requirement CTL-074, test `TestWindowAsk`.

## Consequences

- A button with its own procedure may ask by itself (`Ask` in `onclick`), e.g. differently depending on the state; the
  attribute is for the ordinary case. There is no separate `beforeclick`: `onclick` is already a program procedure.
- `ondelete` on `<files>` (the program decides whether to delete) has not been created; it will come when a real
  program needs it. ADR 0014 point 6: deleting without a question stays the default.
