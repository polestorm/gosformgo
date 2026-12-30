# Requirements: binding and events

Status: accepted

| Id | Requirement |
|---|---|
| RUN-001 | `Bind` checks at start whether the program's struct has a field for every name, a method for every procedure, values and sources, also the fields of a grid row; it reports all the gaps at once (K3). |
| RUN-002 | The page shows the initial state set by the file and the procedure `onshow`. |
| RUN-003 | A change of a control calls its `onchange`; the program sends back the HTML of only those elements that changed, and does not send a control its own value back (ADR 0005 point 27a). |
| RUN-004 | Values in braces are computed after every event; an attribute pointing to a check box follows it (point 13a). |
| RUN-005 | The program rejects a change of a hidden, disabled or read-only control and cell, and an item outside the list (K4). |
| RUN-006 | A button click calls `onclick` after the current values are accepted; an unavailable button does not work. |
| RUN-007 | An outdated state number and a failure of a procedure end with the whole form being sent; the failure is reported to the page. |
| RUN-008 | `Contract.Skeleton` prints a Go struct and empty methods that bind to the form without corrections. |
| RUN-009 | Temporary table (point 19): a table procedure gets the row number, the page reports the selected row, the program adds and removes rows and shows an error in a cell. |
| RUN-010 | Cursor (ADR 0017): `<form focus="Nazwa">` points to the control in which the cursor stands after opening; a name that is not a control able to take it is a file error. `SetFocus()` in the program moves the cursor after the procedure ends; the last call wins, and the request works once. |
| RUN-011 | Preview without a program (ADR 0017): `Preview` runs every valid form with sample data, and reports calls of procedures instead of running them; the caller gives the values in braces. `Vocabulary` describes all elements and attributes. |
| RUN-012 | Shared events (ADR 0045): every named element that takes the cursor has `onclick`, `onenter`, `onexit` and `onhover`; an element without the cursor (note, progress) has `onclick` and `onhover`; a container has `onenter` and `onexit`; menus, bars and row actions have only their own events, and in a grid row there are none. The page sends an event only to an element the program listens to (an attribute or a method `{Name}Enter` and the like with `events="by-name"`, whose absence is not a warning). A value changed before leaving arrives before `onexit`; click, enter and hover require a visible and enabled element. `Vocabulary` lists these events, and the contract gives the container of every control (`Field.Parent`). |
