package sform

import "strings"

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

// buttonIcon: przycisk A1…A4 dostaje ikonę roli swojej odpowiedzi; bez ról (Window.Ask z własnymi odpowiedziami)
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

const reasonSource = `<form name="SformReason" focus="Reason">
  <note name="Question"/>
    <edit name="Reason" caption="{ReasonLabel}" lines="3" required="true" width="wide"/>
  <buttons>
    <button name="Cancel" caption="{CancelText}" cancel="true" result="cancel"/>
    <button name="Ok" caption="OK" default="true" result="ok"/>
  </buttons>
</form>`

type reasonDialog struct {
	Question   Note
	Reason     Edit
	Cancel, Ok Button

	label, cancel string
}

func (f *reasonDialog) ReasonLabel() string { return f.label }
func (f *reasonDialog) CancelText() string  { return f.cancel }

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

// Ask shows a question in a modal window, like MessageDlg in Delphi, and returns the answer the user chose:
// one of answers, of which the first is the default one and the one Esc gives. It returns "" when the window
// was abandoned. With
// no answers given the only one is "OK". Call it only from an event procedure. For a reason use AskReason; a
// window that asks for more, such as a password, is a form of the program: see RegisterDialog.
func (w *Window) Ask(text string, answers ...string) string {
	if len(answers) == 0 {
		answers = []string{"OK"}
	}
	if len(answers) > 4 {
		panic("sform: Ask takes at most four answers")
	}
	return w.ShowModal(askFormName, &askForm{Question: Note{Text: text}, answers: answers, tone: questionTone("", len(answers))})
}

// AskReason shows a question with a field for the reason, such as "Why is the document withdrawn?", and
// returns what the user wrote, with ok set when they confirmed it. The reason is required: OK does not close
// the window while the field is empty. It returns "", false when the user cancelled or abandoned the window.
// Call it only from an event procedure. A window that asks for a password is a form of the program: see
// RegisterDialog.
func (w *Window) AskReason(text string) (reason string, ok bool) {
	loc := w.app().locale()
	f := &reasonDialog{Question: Note{Text: text}, label: loc.msg("reason"), cancel: loc.msg("browse-cancel")}
	if w.ShowModal(reasonDialogName, f) != "ok" {
		return "", false
	}
	return strings.TrimSpace(f.Reason.Value), true
}
