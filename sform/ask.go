package sform

import (
	"cmp"
	"slices"
	"strings"
)

// Okno pytania: odpowiednik MessageDlg. To zwykły formularz z RegisterDialog.

const askFormName = "SformAsk"

// focus: przycisk domyślny ma fokus od razu, więc Enter zaraz po otwarciu wybiera go (odmowę przy pytaniu
// przed czynnością, ADR 0040 pkt 3), także gdy użytkownik nie kliknął jeszcze w okno.
const askSource = `<form name="SformAsk" caption="{Title}" focus="A1" copyable="true">
  <note name="Question" tone="{Tone}"/>
  <note name="Subject" visible="{HasSubject}"/>
  <buttons>
    <button name="A4" caption="{Answer4}" result="{Answer4}" visible="{Has4}"/>
    <button name="A3" caption="{Answer3}" result="{Answer3}" visible="{Has3}"/>
    <button name="A2" caption="{Answer2}" result="{Answer2}" visible="{Has2}"/>
    <button name="A1" caption="{Answer1}" result="{Answer1}" default="true" cancel="true"/>
  </buttons>
  <check name="Skip" caption="{SkipText}" visible="{Skippable}"/>
</form>`

type askForm struct {
	Question       Note
	Subject        Note  // czego dotyczy pytanie, np. nazwa usuwanego pliku (confirmdelete na liście plików)
	Skip           Check // „Nie pokazuj więcej tego komunikatu” przy confirmskip (confirm.go)
	A1, A2, A3, A4 Button

	answers     []string
	icons       []string // ikony przycisków w kolejności answers, według roli odpowiedzi (ADR 0040 pkt 22)
	skippable   bool
	skipText    string
	title, tone string                             // tytuł okna i znaczenie notatki z rodzaju pytania (Question.Title, Question.Kind)
	then        func(page *Runtime, answer string) // w zdarzeniu odpowiedzi, na stronie okna pytania (confirm.go)
}

func (f *askForm) answered(page *Runtime, answer string) {
	if f.then != nil {
		f.then(page, answer)
	}
}

func (f *askForm) answer(i int) string {
	if i < len(f.answers) {
		return f.answers[i]
	}
	return ""
}

// buttonIcon: przycisk A1…A4 dostaje ikonę roli swojej odpowiedzi; bez ról (Window.Ask z Choices)
// tylko samo „OK” ma znaczek zatwierdzenia.
func (f *askForm) buttonIcon(name string) string {
	i := int(name[len(name)-1] - '1')
	if f.icons == nil && len(f.answers) == 1 && f.answers[0] == "OK" {
		return "confirm"
	}
	if strings.HasPrefix(name, "A") && i >= 0 && i < len(f.icons) {
		return f.icons[i]
	}
	return ""
}

func (f *askForm) Answer1() string  { return f.answer(0) }
func (f *askForm) Answer2() string  { return f.answer(1) }
func (f *askForm) Answer3() string  { return f.answer(2) }
func (f *askForm) Answer4() string  { return f.answer(3) }
func (f *askForm) Has2() bool       { return len(f.answers) > 1 }
func (f *askForm) Has3() bool       { return len(f.answers) > 2 }
func (f *askForm) Has4() bool       { return len(f.answers) > 3 }
func (f *askForm) Skippable() bool  { return f.skippable }
func (f *askForm) HasSubject() bool { return f.Subject.Text != "" }
func (f *askForm) SkipText() string { return f.skipText }
func (f *askForm) Title() string    { return f.title }
func (f *askForm) Tone() string     { return f.tone }

// Okno powodu (ADR 0022 pkt 6): pytanie, pole na powód wymagane przed „OK” i „Anuluj”. Hasła biblioteka nie
// pyta: to osobna odpowiedzialność programu (RegisterDialog).

const reasonDialogName = "SformReason"

const reasonSource = `<form name="SformReason" caption="{Title}" focus="Reason" copyable="true">
  <note name="Question" tone="{Tone}"/>
  <note name="Subject" visible="{HasSubject}"/>
    <edit name="Reason" caption="{ReasonLabel}" lines="3" required="true" width="wide"/>
  <buttons>
    <button name="Cancel" caption="{CancelText}" cancel="true" result="cancel"/>
    <button name="Ok" caption="{OkText}" default="true" result="ok"/>
  </buttons>
</form>`

type reasonDialog struct {
	Question   Note
	Subject    Note // czego dotyczy pytanie (Question.Subject)
	Reason     Edit
	Cancel, Ok Button

	label, ok, cancel, title, tone, okIcon string
}

func (f *reasonDialog) ReasonLabel() string { return f.label }
func (f *reasonDialog) OkText() string      { return f.ok }
func (f *reasonDialog) CancelText() string  { return f.cancel }
func (f *reasonDialog) Title() string       { return f.title }
func (f *reasonDialog) Tone() string        { return f.tone }
func (f *reasonDialog) HasSubject() bool    { return f.Subject.Text != "" }

// buttonIcon: przyciski okna powodu mają ikony ról jak okno pytania (ADR 0040 pkt 22).
func (f *reasonDialog) buttonIcon(name string) string {
	switch name {
	case "Ok":
		return cmp.Or(f.okIcon, "confirm")
	case "Cancel":
		return "cancel"
	}
	return ""
}

func registerAsk(a *App) {
	for _, d := range []struct {
		source   string
		register func(*Form) error
	}{
		{askSource, func(f *Form) error { return RegisterDialog[askForm](a, f) }},
		{reasonSource, func(f *Form) error { return RegisterDialog[reasonDialog](a, f) }},
	} {
		form, err := Parse(strings.NewReader(d.source))
		if err != nil {
			panic(err)
		}
		if err := d.register(form); err != nil {
			panic(err)
		}
	}
}

// Ask shows a question or a message in a modal window, like MessageDlg in Delphi, and returns the answer. It is
// the one call for every question of a program; what the window asks is set by the fields of q:
//
//   - Answers picks a set: "yesno" (the default), "okcancel", "ok" (a message with one button) or
//     "yesnocancel"; Yes, No and Cancel give own texts of its buttons. Response.Reply says what the user chose.
//   - Choices gives own answers instead, such as "PDF", "XML", "Both", "Cancel": up to four, shown in this order.
//     Response.Choice is the text the user chose.
//   - Kind "delete" asks before something is removed: Text, Yes and No may stay empty, and Subject names the
//     thing, such as Question{Kind: "delete", Subject: "Invoice FV/12"}.
//   - Reason adds a field for a reason, such as "Why is the document withdrawn?", with OK and Cancel (Yes and
//     Cancel give own texts). OK does not close the window while the field is empty; Response.Reason holds what
//     the user wrote.
//
// The safe answer is the last button, and Esc, closing or abandoning the window gives it: No with two answers,
// Cancel with three, OK for a message, the last of Choices, Cancel with Reason. It is also the default one, the one
// Enter gives right away, except with Reason, where Enter gives OK after a reason was written. With Skip set (for
// Answers only), a question the owner agreed to for good is not shown and Ask returns ReplyYes. Outside an App, as
// in a preview, there is no window and Ask returns ReplyYes with the first of Choices. Call it only from an event
// procedure. A window that asks for more, such as a password, is a form of the program: see RegisterDialog.
func (w *Window) Ask(q Question) Response {
	switch {
	case len(q.Choices) > 4:
		panic("sform: Ask takes at most four choices")
	case q.Skip != "" && (len(q.Choices) > 0 || q.Reason):
		panic("sform: Skip goes with Answers only, not with Choices or Reason")
	case len(q.Choices) > 0 && q.Reason:
		panic("sform: Ask takes Choices or Reason, not both")
	}
	if w.rt == nil || w.rt.app == nil {
		a := Response{Reply: ReplyYes}
		if len(q.Choices) > 0 {
			a.Choice = q.Choices[0]
		}
		return a
	}
	switch {
	case q.Reason:
		return w.askReason(q)
	case len(q.Choices) > 0:
		return w.askChoices(q)
	}
	skip := ""
	if q.Skip != "" {
		skip = "program\x1f" + q.Skip // osobno od kluczy confirm z pliku
	}
	r, _ := w.rt.choose(q, skip, nil)
	return Response{Reply: r}
}

// askChoices: własne odpowiedzi stoją w podanej kolejności, ostatnia jest bezpieczna (A1: domyślna, pod Esc).
// Porzucone okno i dwie jednakowe odpowiedzi dają ostatnią. Reply: zgoda przy każdej poza ostatnią.
func (w *Window) askChoices(q Question) Response {
	q = q.withDefaults(w.app().locale())
	safe := q.Choices[len(q.Choices)-1]
	answers := slices.Clone(q.Choices)
	slices.Reverse(answers) // A1 to ostatnia odpowiedź, A4 pierwsza
	if len(slices.Compact(slices.Sorted(slices.Values(answers)))) != len(answers) {
		return Response{Reply: ReplyNo, Choice: safe}
	}
	f := &askForm{Question: Note{Text: q.Text}, Subject: Note{Text: q.Subject}, answers: answers, title: q.Title, tone: questionTone(q.Kind, len(answers))}
	got := w.ShowModal(askFormName, f)
	if got == "" || !slices.Contains(q.Choices, got) || got == safe {
		return Response{Reply: ReplyNo, Choice: safe}
	}
	return Response{Reply: ReplyYes, Choice: got}
}

// askReason: okno z polem powodu, wymaganym przed „OK” (ADR 0022 pkt 6).
func (w *Window) askReason(q Question) Response {
	loc := w.app().locale()
	q = q.withDefaults(loc)
	kind := cmp.Or(q.Kind, "question")
	f := &reasonDialog{Question: Note{Text: q.Text}, Subject: Note{Text: q.Subject}, label: loc.msg("reason"), ok: cmp.Or(q.Yes, "OK"),
		cancel: cmp.Or(q.Cancel, loc.msg("browse-cancel")), title: q.Title, tone: questionTone(kind, 2), okIcon: q.consentIcon()}
	if w.ShowModal(reasonDialogName, f) != "ok" {
		return Response{Reply: ReplyNo}
	}
	return Response{Reply: ReplyYes, Reason: strings.TrimSpace(f.Reason.Value)}
}
