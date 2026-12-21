package sform

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// Pytanie przed czynnością (ADR 0040): confirm="…" na tym, co się klika (przycisk, pozycja menu, przycisk paska),
// confirmdelete="…" na liście plików i tabeli, przed usunięciem. Pyta biblioteka, oknem Ask, zanim zawoła
// cokolwiek z programu, więc program (w Go czy w języku skryptowym) nie potrzebuje do tego kodu.
//
// confirmskip="true" (ADR 0040 pkt 6–9) dokłada do okna pole „Nie pokazuj więcej tego komunikatu”: zaznaczone
// razem z „Tak” zapamiętuje zgodę właściciela w ustawieniach aplikacji (App.Settings, klucz appSettings), a czynność
// askagain albo Window.AskAgain przywraca wszystkie pytania.

// Odpowiedzi (ADR 0040 pkt 12–14): confirmanswers wybiera parę z języka programu (yesno domyślnie, okcancel),
// a confirmyes i confirmno podają własny tekst zgody albo odmowy, każdy osobno. Domyślna zostaje odmowa.

// confirmOptions to atrybuty, które mają sens tylko przy pytaniu.
var confirmOptions = map[string]attrSpec{
	"confirmskip": boolLit, "confirmanswers": enum("yesno", "okcancel"), "confirmyes": textRef, "confirmno": textRef,
}

// confirmAttrs to atrybuty pytania przed kliknięciem; confirmDeleteAttrs przed usunięciem.
var (
	confirmAttrs       = attrs(map[string]attrSpec{"confirm": textRef}, confirmOptions)
	confirmDeleteAttrs = attrs(map[string]attrSpec{"confirmdelete": textRef}, confirmOptions)
)

// askAgainAction to czynność standardowa, którą wykonuje sama biblioteka: przywraca pytania pominięte przez
// właściciela. Program nie dostaje jej w Action.
const askAgainAction = "askagain"

// checkConfirm: opcje pytania mają sens tylko przy pytaniu, a zgoda i odmowa muszą się różnić, bo odpowiedź
// to tekst wybranego przycisku.
func (p *parser) checkConfirm(n *Node) {
	_, ask := n.attrs["confirm"]
	_, del := n.attrs["confirmdelete"]
	for _, key := range slices.Sorted(maps.Keys(confirmOptions)) {
		if _, ok := n.attrs[key]; ok && !ask && !del {
			p.fail(n.Line, CodeConflict, "%s needs a question: confirm or confirmdelete", key)
		}
	}
	yes, no := n.attrs["confirmyes"], n.attrs["confirmno"]
	if yes.Raw != "" && !yes.Ref && yes.Raw == no.Raw && !no.Ref {
		p.fail(n.Line, CodeConflict, "confirmyes and confirmno are the same text %q", yes.Raw)
	}
}

// Question is a question with a Yes and a No answer that a program asks with Window.Confirm, the same as the
// attributes confirm and confirmdelete of a form file ask before an action.
type Question struct {
	Text string // the question, such as "Delete the invoice FV/12?"
	// Answers is the pair of answers in the program's language: "yesno" (Yes and No, the default) or
	// "okcancel" (OK and Cancel).
	Answers string
	Yes, No string // own texts of the consent and the refusal, such as "Delete table"; empty: from Answers
	// Skip, when not empty, adds "Don't show this message again" to the window and names the question for the
	// consent kept with it, such as the window name and the question as written in the script, without values
	// put into it. The same Skip is the same question; App.AskAgain and type="askagain" bring it back.
	Skip string
}

// Confirm asks the question in a modal window and reports whether the user agreed. The refusal is the default
// answer, so Enter does not agree by habit. With Skip set, a question the owner agreed to for good is not asked
// and Confirm returns true. Outside an App, as in a preview, there is no window and Confirm returns true, like
// confirm in a form file. Call it only from an event procedure.
func (w *Window) Confirm(q Question) bool {
	if w.rt == nil {
		return true
	}
	skip := ""
	if q.Skip != "" {
		skip = "program\x1f" + q.Skip // osobno od kluczy confirm z pliku
	}
	return w.rt.ask(q, skip)
}

// ask zadaje pytanie oknem Ask; skip to klucz zgody na stałe, pusty bez pola „Nie pokazuj więcej”. Bez App
// (podgląd, samo Bind) okna nie ma i odpowiedź to zgoda.
func (rt *Runtime) ask(q Question, skip string) bool { return rt.askThen(q, skip, nil) }

// askThen pyta jak ask; then, gdy nie jest nil, biegnie przy zgodzie jeszcze w zdarzeniu odpowiedzi, na stronie okna
// pytania (page), zanim procedura, która pyta, ruszy dalej. Wtedy askThen zwraca false: zgodę już obsłużono.
// Zgoda pytania zadanego wcześniej na stałe nie otwiera okna i zwraca true.
func (rt *Runtime) askThen(q Question, skip string, then func(page *Runtime)) bool {
	if q.Text == "" || rt.app == nil || rt.app.classes[askFormName] == nil {
		return true
	}
	owner := rt.settingsOwner()
	if skip != "" && rt.app.skipped(owner, skip) {
		return true
	}
	loc := rt.locale()
	ok, no := loc.msg("yes"), loc.msg("no")
	if q.Answers == "okcancel" {
		ok, no = "OK", loc.msg("browse-cancel")
	}
	ok, no = cmp.Or(q.Yes, ok), cmp.Or(q.No, no)
	if ok == no { // odpowiedź to tekst przycisku: dwóch jednakowych nie da się rozróżnić
		return false
	}
	f := &askForm{Question: Note{Text: q.Text}, answers: []string{no, ok}, skippable: skip != "", skipText: loc.msg("ask-skip")}
	f.then = func(page *Runtime, answer string) {
		if answer != ok {
			return
		}
		if skip != "" && f.Skip.Value {
			rt.app.skip(owner, skip) // od razu: yes może zakończyć program
		}
		if then != nil {
			then(page)
		}
	}
	return rt.showModal(askFormName, []any{f}) == ok && then == nil
}

// confirmed mówi, czy czynność może iść dalej: bez atrybutu tak; z nim decyduje użytkownik w oknie z odpowiedziami
// „Tak” i „Nie” albo wybranymi (domyślnie odmowa, żeby Enter nie potwierdzał odruchowo). Bez App (podgląd, samo
// Bind) okna nie ma i czynność idzie bez pytania. Pytanie, na które właściciel zgodził się na stałe, nie pada.
func (rt *Runtime) confirmed(n *Node, key string) bool {
	if _, ok := n.attrs[key]; !ok {
		return true
	}
	q, skip := rt.question(n, key)
	return rt.ask(q, skip)
}

// question czyta pytanie z atrybutów elementu; skip to klucz zgody na stałe albo "" bez confirmskip.
func (rt *Runtime) question(n *Node, key string) (q Question, skip string) {
	q = Question{Answers: n.attrs["confirmanswers"].Raw}
	q.Text, _ = rt.textProp(n, key)
	q.Yes, _ = rt.textProp(n, "confirmyes")
	q.No, _ = rt.textProp(n, "confirmno")
	if n.attrs["confirmskip"].Raw == "true" {
		skip = rt.questionKey(n, key)
	}
	return q, skip
}

// askedAgain: czynność askagain przywraca pytania i mówi o tym krótko oknem z „OK”.
func (rt *Runtime) askedAgain() {
	if rt.app == nil { // bez App (podgląd, samo Bind) nie ma czego przywracać
		return
	}
	rt.app.AskAgain(rt.settingsOwner())
	if rt.app.classes[askFormName] != nil {
		rt.showModal(askFormName, []any{&askForm{Question: Note{Text: rt.locale().msg("asked-again")}, answers: []string{"OK"}}})
	}
}

// questionKey: pytanie to formularz, element (nazwa; element bez nazwy stoi pod pustą), rodzaj pytania i zapis
// pytania oraz odpowiedzi w pliku. Tekst w klamrach to nazwa pola programu, nie wartość, więc zgoda nie zależy od
// tego, co program wstawia; zmiana stałego tekstu pytania albo odpowiedzi w pliku to inne pytanie i pada od nowa.
// Odpowiedzi dochodzą do klucza tylko wtedy, gdy plik je podaje, więc zgody sprzed pkt 12 zostają ważne.
func (rt *Runtime) questionKey(n *Node, key string) string {
	parts := []string{rt.formName(), n.attrs["name"].Raw, key, n.attrs[key].Raw}
	for _, opt := range []string{"confirmanswers", "confirmyes", "confirmno"} {
		if v, ok := n.attrs[opt]; ok {
			parts = append(parts, opt+"="+v.Raw)
		}
	}
	return strings.Join(parts, "\x1f")
}

func (a *App) skipped(owner, question string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Contains(a.appOf(owner).Skipped, question)
}

func (a *App) skip(owner, question string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.appOf(owner)
	if !slices.Contains(s.Skipped, question) {
		s.Skipped = append(s.Skipped, question)
		slices.Sort(s.Skipped)
		a.keepApp(owner, s)
	}
}

// AskAgain brings back every question that the owner (the key from App.Owner, "local" without it) chose not to
// see again with confirmskip, so the next action asks again. The standard action type="askagain" does the same
// for the owner of the window.
func (a *App) AskAgain(owner string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s := a.appOf(owner); len(s.Skipped) > 0 {
		s.Skipped = nil
		a.keepApp(owner, s)
	}
}

// AskAgain brings back the questions that the owner of the window chose not to see again; see App.AskAgain.
func (w *Window) AskAgain() {
	if rt := w.rt; rt != nil && rt.app != nil {
		rt.app.AskAgain(rt.settingsOwner())
	}
}
