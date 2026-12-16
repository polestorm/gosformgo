package sform

import "strings"

// Okno pytania: odpowiednik MessageDlg. To zwykły formularz z RegisterDialog.

const askFormName = "SformAsk"

const askSource = `<form name="SformAsk">
  <note name="Question"/>
  <buttons>
    <button name="A4" caption="{Answer4}" result="{Answer4}" visible="{Has4}"/>
    <button name="A3" caption="{Answer3}" result="{Answer3}" visible="{Has3}"/>
    <button name="A2" caption="{Answer2}" result="{Answer2}" visible="{Has2}"/>
    <button name="A1" caption="{Answer1}" result="{Answer1}" default="true"/>
  </buttons>
</form>`

type askForm struct {
	Question       Note
	A1, A2, A3, A4 Button

	answers []string
}

func (f *askForm) answer(i int) string {
	if i < len(f.answers) {
		return f.answers[i]
	}
	return ""
}

func (f *askForm) Answer1() string { return f.answer(0) }
func (f *askForm) Answer2() string { return f.answer(1) }
func (f *askForm) Answer3() string { return f.answer(2) }
func (f *askForm) Answer4() string { return f.answer(3) }
func (f *askForm) Has2() bool      { return len(f.answers) > 1 }
func (f *askForm) Has3() bool      { return len(f.answers) > 2 }
func (f *askForm) Has4() bool      { return len(f.answers) > 3 }

func registerAsk(a *App) {
	form, err := Parse(strings.NewReader(askSource))
	if err != nil {
		panic(err)
	}
	if err := RegisterDialog[askForm](a, form); err != nil {
		panic(err)
	}
}

// Ask shows a question in a modal window, like MessageDlg in Delphi, and returns the answer the user chose:
// one of answers, of which the first is the default one. It returns "" when the window was abandoned. With
// no answers given the only one is "OK". Call it only from an event procedure. A window that asks for more than
// a choice, such as a reason or a password, is a form of the program: see RegisterDialog.
func (w *Window) Ask(text string, answers ...string) string {
	if len(answers) == 0 {
		answers = []string{"OK"}
	}
	if len(answers) > 4 {
		panic("sform: Ask takes at most four answers")
	}
	return w.ShowModal(askFormName, &askForm{Question: Note{Text: text}, answers: answers})
}
