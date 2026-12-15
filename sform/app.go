package sform

import (
	"net/http"
)

// App is a program with several forms, like the list of forms of a Delphi application. Every form is created
// once and keeps its state; the first form added is the main one. A form struct that has a field of type
// Window can open and close forms from its event procedures.
type App struct {
	// Lang is the language of the windows, for example "pl". Set it before adding forms.
	Lang string
	// Theme names the look of the whole program. It becomes the attribute data-sf-theme of every page, so a
	// style sheet can redefine the --sf-* variables for it; no control needs a class of its own.
	Theme string
	// CSS is appended to the shared style sheet: the place for themes and the program's own variables.
	CSS string

	forms map[string]*Runtime
	main  string
}

// NewApp returns an empty application with windows in the given language.
func NewApp(lang string) *App {
	return &App{Lang: lang, forms: map[string]*Runtime{}}
}

// Add binds form to target (see Bind) and makes it a form of the application under the form's name.
func (a *App) Add(form *Form, target any) (*Runtime, error) {
	name := form.Contract.FormName
	if _, dup := a.forms[name]; dup {
		return nil, &BindError{[]string{"the application already has a form named " + name}}
	}
	rt, err := Bind(form, target)
	if err != nil {
		return nil, err
	}
	rt.app = a
	if a.Lang != "" {
		rt.Lang = a.Lang
	}
	a.forms[name] = rt
	if a.main == "" {
		a.main = name
	}
	return rt, nil
}

// Handler serves every form under its name, for example /CustomerForm/, and sends "/" to the main form.
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	for name, rt := range a.forms {
		mux.Handle("/"+name+"/", http.StripPrefix("/"+name, rt.Handler()))
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		relativeRedirect(w, a.main+"/")
	})
	return mux
}

// Window gives a form's event procedures access to the program's windows. Declare a field of this type in
// the form struct (by convention named Window); Bind fills it in.
type Window struct {
	rt *Runtime
}

func (w *Window) target(form string) (*Runtime, *Runtime) {
	if w.rt == nil || w.rt.app == nil {
		panic("sform: this form is not part of an App, so it cannot open or close forms")
	}
	target := w.rt.app.forms[form]
	if target == nil {
		panic("sform: the application has no form named " + form)
	}
	return w.rt, target
}

// Open shows another form of the application in place of this one, like Show in Delphi. The other form keeps
// the state it had; its onshow procedure runs again. The procedure that called Open continues at once.
func (w *Window) Open(form string) {
	rt, target := w.target(form)
	target.st.Lock()
	target.opener, target.modal, target.result = rt.app.nameOf(rt), false, nil
	target.st.Unlock()
	target.reshow.Store(true)
	rt.st.Lock()
	rt.nav = "../" + form + "/"
	rt.st.Unlock()
}

// ShowModal shows another form as a modal window and waits until that form closes; it returns the result the
// form gave to CloseWith, or "" for Close. While the modal window is open this form cannot be used. Call it
// only from an event procedure.
func (w *Window) ShowModal(form string) string {
	rt, target := w.target(form)
	if !rt.inEvent {
		panic("sform: ShowModal can be called only from an event procedure")
	}
	if target == rt {
		panic("sform: a form cannot show itself as a modal window")
	}
	result := make(chan string, 1)
	target.st.Lock()
	target.opener, target.modal, target.result = rt.app.nameOf(rt), true, result
	target.st.Unlock()
	target.reshow.Store(true)
	// Po zamknięciu okna strona tego formularza otworzy się, zanim procedura dobiegnie końca:
	// dostanie stan z tej chwili i sama zgłosi się po końcowy.
	page := rt.render()
	rt.liveMu.Lock()
	rt.livePage = page
	rt.liveMu.Unlock()
	rt.st.Lock()
	rt.waiting = form
	rt.st.Unlock()
	rt.modalCh <- "../" + form + "/" // strona przechodzi do okna; procedura czeka niżej
	return <-result
}

// Close closes this form and returns to the form that opened it (or to the main form).
func (w *Window) Close() { w.CloseWith("") }

// CloseWith closes this form like Close; when the form was shown with ShowModal, result is what ShowModal
// returns to the procedure that is waiting.
func (w *Window) CloseWith(result string) {
	if w.rt == nil || w.rt.app == nil {
		panic("sform: this form is not part of an App, so it cannot open or close forms")
	}
	rt := w.rt
	rt.st.Lock()
	back, waiting := rt.opener, rt.result
	rt.modal, rt.result = false, nil
	if back == "" {
		back = rt.app.main
	}
	rt.nav = "../" + back + "/"
	rt.st.Unlock()
	if waiting != nil {
		opener := rt.app.forms[back]
		opener.st.Lock()
		opener.waiting = ""
		opener.st.Unlock()
		waiting <- result
	}
}

func (a *App) nameOf(rt *Runtime) string { return rt.form.Contract.FormName }
