package sform

import (
	"errors"
	"strings"
)

// Okno pytania: odpowiednik MessageDlg. To zwykły formularz biblioteki, pokazywany modalnie.

const askFormName = "SformAsk"

const askSource = `<form name="SformAsk" oncreate="FormCreate">
  <note name="Question"/>
  <buttons>
    <button name="A4" caption="{Caption4}" visible="{Has4}" onclick="Click4"/>
    <button name="A3" caption="{Caption3}" visible="{Has3}" onclick="Click3"/>
    <button name="A2" caption="{Caption2}" visible="{Has2}" onclick="Click2"/>
    <button name="A1" caption="{Caption1}" default="true" onclick="Click1"/>
  </buttons>
</form>`

type askArg struct {
	text    string
	answers []string
}

type askForm struct {
	Window         Window
	Question       Note
	A1, A2, A3, A4 Button

	text    string
	answers []string
}

func (f *askForm) FormCreate() { f.Question.Text = f.text }

func (f *askForm) caption(i int) string {
	if i < len(f.answers) {
		return f.answers[i]
	}
	return ""
}

func (f *askForm) Caption1() string { return f.caption(0) }
func (f *askForm) Caption2() string { return f.caption(1) }
func (f *askForm) Caption3() string { return f.caption(2) }
func (f *askForm) Caption4() string { return f.caption(3) }
func (f *askForm) Has2() bool       { return len(f.answers) > 1 }
func (f *askForm) Has3() bool       { return len(f.answers) > 2 }
func (f *askForm) Has4() bool       { return len(f.answers) > 3 }
func (f *askForm) Click1()          { f.Window.CloseWith(f.caption(0)) }
func (f *askForm) Click2()          { f.Window.CloseWith(f.caption(1)) }
func (f *askForm) Click3()          { f.Window.CloseWith(f.caption(2)) }
func (f *askForm) Click4()          { f.Window.CloseWith(f.caption(3)) }

func registerAsk(a *App) {
	form, err := Parse(strings.NewReader(askSource))
	if err != nil {
		panic(err)
	}
	create := func(c *Create) (*askForm, error) {
		arg, ok := c.Arg.(askArg)
		if !ok {
			return nil, errors.New("this form is shown only by Window.Ask")
		}
		return &askForm{text: arg.text, answers: arg.answers}, nil
	}
	if err := Register(a, form, create); err != nil {
		panic(err)
	}
	a.classes[askFormName].internal = true
}

// Ask shows a question in a modal window, like MessageDlg in Delphi, and returns the answer the user chose:
// one of answers, of which the first is the default one. It returns "" when the window was abandoned. With
// no answers given the only one is "OK". Call it only from an event procedure.
func (w *Window) Ask(text string, answers ...string) string {
	if len(answers) == 0 {
		answers = []string{"OK"}
	}
	if len(answers) > 4 {
		panic("sform: Ask takes at most four answers")
	}
	return w.ShowModal(askFormName, askArg{text, answers})
}
