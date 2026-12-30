# 0011 Form instances: one program, many windows and many users

Status: **accepted; done; points 15 and 16 according to ADR 0012 points 18–20 (pin, default settings)** · 2026-12-15
(direction and points 8–16 agreed with Michał; points 1–7 are Claude's details consistent with the direction)

## Implementation state (2026-12-15)

Done and covered by tests (`requirements/app.md`): instances with an identifier in the address, single-instance
and multi-instance forms, owner, expiry and limits, one active view, placeholder pages, `Ask`,
"start over". Deviations and clarifications from the implementation, confirmed by Michał on 2026-12-15:

- **Registration is a package function, not a method:** `sform.Register(app, form, func(c *sform.Create) (*InvoiceForm,
  error) {…})` and `sform.RegisterSingle`. Thanks to the type from the constructor, a mismatch between program and
  form shows up at registration (K3), not only when someone opens the form.
- **`oncreate`:** a new form attribute, the equivalent of `OnCreate`. Loading the file gives the controls their initial
  values, so what the constructor wrote into the control fields would be overwritten. The constructor remembers
  the argument and the dependencies, and the `oncreate` procedure fills the form, once, after loading.
- **The "start over" attribute is called `startover="true"`.**
- **A single-instance form also disappears after `Close`** (the next opening creates it anew); a form added through
  `Add` keeps its state.
- **An abandoned modal window** that has expired returns an empty result, so that the waiting procedure can finish.
- **The warning before expiry** appears 5 minutes before the end (or after 80% of the time, when it is shorter).

Not done: the settings store, the split of grid state (point 15), the pin and "default settings" (point 16):
they wait for the grid component, because only it has something to remember. Live notifications (point 13) wait for
a channel from the program to the page. The warning before expiry was not checked in the browser (it requires
waiting).

## Problem

In Delphi each user runs their own process: `Form1` with its fields exists once **per user**.
In a network program there is one process and many users. Today `App.Add(form, &InvoiceForm{})` gets
one ready structure, so:

- everyone sees and changes **the same fields**: Anna types a NIP, Piotr refreshes the page and sees Anna's NIP;
- there is one token and one page version counter per form, so a second browser (or a second tab)
  invalidates the state of the first;
- the events of one form go in order under one lock: Anna's long procedure (or her open modal
  window) stops Piotr;
- `Window.Open` stores "who opened" in the form, not with the user.

For a local window (ksefbridge) this is correct: one user, one state, as in Delphi. For QMS.Studio
it is not.

## Direction (Michał, 2026-12-15): a form instance with an identifier

As in Delphi: the form class (`TInvoiceForm`) is one thing, and the instance (`Form: TForm`, the result of `Create`)
another. **Each opening of a form creates an instance with its own identifier, and every contact between the page
and the program carries that identifier.** It does not matter whether two instances were opened by one user (two
invoices in two tabs) or by two people in team work: they are simply two instances. Claude's earlier proposal
("a set of forms per session") is replaced by this: the session stops being a container for state.

## Proposed details (Claude, for discussion)

1. **The program registers a class, i.e. a recipe:** `app.Register(form, func(c *sform.Create) any { return
   &InvoiceForm{db: db} })`. An instance has its own fields, token, page version, event lock and progress, so
   instances do not see each other and do not block each other.
2. **The identifier is in the address:** `/InvoiceForm/7f3a…/`. Entering `/InvoiceForm/` creates an instance
   and redirects to its address. The identifier is random, not sequential.
3. **Opening from a procedure as in Delphi:** `w.Open("InvoiceForm", arg)` creates a new instance (the equivalent of
   `TInvoiceForm.Create` + `Show`) and passes it an argument (e.g. a record number); `ShowModal` likewise, and waits
   for the result. "Who opened me" points to an instance, not a form name, so `Close` returns to the right one.
4. **End of life:** `Close` removes the instance (like `caFree`); an instance without events for a given time is
   removed by itself; there is a limit on the number of instances.
5. **A local program does not change:** `app.Add(form, target)` stays as "one instance of this class,
   created at once" (the global variable `Form1` from Delphi).
6. **The program says whom an instance belongs to.** The identifier in the address alone cannot be a pass in a
   program for many people. The program provides `app.Owner(r *http.Request) (key string, value any)` (sign-in
   belongs to it; in QMS `goauthgo`): the instance remembers the owner's key and answers only to them, and the value
   (e.g. the signed-in user) is given to the recipe. In a local program there is one owner.
7. **Shared data is the program's business** (database, record locks).

## Agreements (Michał, 2026-12-15)

8. **[U] The program chooses the kind of form at registration** (it is a property of the class, not of the call):
   multi-instance (`app.Register`) or single-instance (`app.RegisterSingle`; names to be confirmed
   when writing the code). "One" means one per owner: entering the address without an identifier or `Open`
   shows the existing instance and creates it only the first time. `app.Add(form, object)` is one
   instance for the whole program (local window).
9. **[U] The same address in two tabs is the same instance; one view is active, the one opened last.**
   We do not lock the address (the program does not reliably know whether a tab is alive). Each page load gets a view
   number; the previous view at the next contact (and in the same browser at once, through a channel between
   tabs) shows „Formularz jest otwarty w innym oknie” ("The form is open in another window") with the button „Użyj
   tutaj” ("Use here"). Refreshing the page and reopening after an accidental close simply work. When a procedure of
   the instance waits for a modal window, each of its views leads to that window.
10. **[U] Program restart: unsaved work is lost, and we say so plainly.** A page whose instance has ceased to
    exist gets a message and the form opened anew, never a bare error nor a silently empty form.
    sform does not save the state of instances. A door for later, without a decision today: a form may itself
    hand over and accept a draft (a pair of methods), and the program indicates where to keep it.

11. **[U] The address of a removed instance depends on the cause.** After `Close` it leads where the
    closing led (to the opener or to the main form), without a message. After expiry or restart the
    page shows a message and a button back to the main form. Recreating the form from an argument
    in the address is left for later.
12. **[U] Limits.** An instance without events expires after a time set by the program (default 30 min); it does
    not expire during a procedure nor with an open modal window. Before expiry the page warns and allows
    extending. Limit of instances per owner (default 50): when exceeded, `Open` reports an error
    with a message, it removes nothing silently. The program sets the limit for the whole program, with no default.
    There is no memory limit in bytes (sform will not measure the program's structure); the approximations are the
    number of instances and the uploaded file limit.
13. **[U] The program detects a change of a record by someone else** (the record version in the database), not sform.
    The library gives a ready question window, the equivalent of `MessageDlg`: `w.Ask(text, answers...)` returns the
    chosen answer; it is built on the modal window from ADR 0010 and replaces custom confirmation forms. Live
    notifications („rekord 17 się zmienił” – "record 17 has changed") later, together with the channel from the
    program to the page, which will also give immediate refreshing of the second tab.

14. **[U] The program gives the owner with one function** asked on every request:
    `app.Owner = func(r *http.Request) (key string, value any, ok bool)`. The key distinguishes owners, the value
    (e.g. the signed-in user) goes to the form constructor, `ok == false` sends to the sign-in address
    given by the program. **Without `Owner` there is one owner and sform accepts only local requests**;
    exposing to the network without `Owner` ends in a refusal with a message. Instances answer only to their own
    key; `app.CloseOwner(key)` closes all instances of the owner (sign-out). The constructor checks permissions to
    the form: it returns an error, and sform shows it instead of the form. sform knows no roles.
15. **[U] Grid state is of two kinds.** The browsing state (page, pointed row, current filter
    and sorting) belongs to the instance. The layout (order, widths and visibility of columns, default
    sorting) is the user's settings for the given grid, shared by its instances. The settings are kept by a
    store given by the program (read and write by the key owner + form + grid); without a store the layout
    lives only in the instance. Saved named filters are a later stage of the grid component.
16. **[U] Pin, default settings and "start over"** (Michał's ideas; Claude proposed the implementation,
    confirmed 2026-12-15). Three buttons in the form header; the renderer draws them, they are not controls in the
    content.
    - **Pin.** "Opt-in" concerns its state, not its visibility: the pin is visible on every form
      in which the user has something to set (grid, tabs etc.), by default **off**, and the
      user switches it on. On means: closing the form also remembers for this user the view state
      that usually is lost with the instance (grid filters and sorting, the selected tab), and the next opening
      restores it. The pin state itself is also a user setting. A form may give up the pin
      (opt-out by a form attribute). A form in which there is nothing to set shows neither the pin nor
      the default settings; the renderer knows this from the kinds of elements, without a declaration.
    - **Default settings.** Forget everything that is remembered for this form and user,
      including the column layout from point 15. [P] Visible only when anything is remembered.
    - **"Start over".** Erases what the user typed and shows the form as freshly opened. [P] Implementation:
      sform does not clear the fields itself (it does not know which values are initial), it creates the instance
      again with the same constructor and the same argument, so a record form returns to the state from the
      database, and an empty one to empty. [U] Opt-in by a form attribute, because it is a button that destroys work;
      when anything was changed, it asks for confirmation (`Ask`). It does not touch the view settings.
    - [U] The pin does not remember the values of data fields (that would be the draft from point 10), only view
      settings. The pin and the default settings require the store from point 15; without it they are not shown.

## What this does not change

The file format, the contract, the HTML renderer or the controls. Only where the state lives changes (`App`,
`Runtime`), which is why it is worth settling this before the grid component, which will also hold state (page,
filter, sorting).
