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

// Question is a question or a message that a program shows with Window.Ask, the same window the attributes
// confirm and confirmdelete of a form file show before an action.
type Question struct {
	Text string // the question, such as "Delete the invoice FV/12?"
	// Title is the title of the window; empty: none.
	Title string
	// Kind is what the window says: "info", "warning", "error", "question" or "delete"; the theme gives the
	// colour and the picture. Empty or unknown: "info" for a message with one button, "question" otherwise.
	// "delete" asks before something is removed, like confirmdelete of a form file: it looks like "warning", the
	// consent has a bin, and what the program leaves empty is filled in the program's language: the question
	// ("Delete?") and, with "yesno" or Reason, Yes ("Delete") and No ("Keep"). Name the thing in Subject.
	Kind string
	// Answers is the set of answers in the program's language: "yesno" (Yes and No, the default), "okcancel"
	// (OK and Cancel), "ok" (one OK, for a message) or "yesnocancel" (Yes, No and Cancel).
	Answers string
	// Own texts of the consent, the refusal and the cancelling, such as "Delete table"; empty: from Answers.
	// With "ok", Yes is the text of the only button; with Reason, Yes and Cancel name its two buttons.
	Yes, No, Cancel string
	// Choices are own answers in place of Answers, up to four, in the order shown; the last is the safe one.
	Choices []string
	// Reason adds a field for a reason, required before OK.
	Reason bool
	// Skip, when not empty, adds "Don't show this message again" to the window and names the question for the
	// consent kept with it, such as the window name and the question as written in the script, without values
	// put into it. The same Skip is the same question; App.AskAgain and type="askagain" bring it back. It goes
	// with Answers only.
	Skip string
	// Subject is what the question is about, such as "Invoice FV/12", in its own line under the question; empty:
	// none. With it a general question stays correct in every language, while the thing changes.
	Subject string
}

// Response is what the user answered in a window of Window.Ask.
type Response struct {
	Reply  Reply  // the consent, the refusal or the cancelling; with Choices, ReplyNo for the last one
	Choice string // with Choices, the text the user chose
	Reason string // with Reason, what the user wrote, without spaces at the ends
}

// Reply is the kind of answer in a window of Window.Ask.
type Reply int

const (
	ReplyNo     Reply = iota // the refusal: No, or Cancel of "okcancel"
	ReplyYes                 // the consent: Yes or OK
	ReplyCancel              // Cancel of "yesnocancel": neither yes nor no
)

// questionKinds to rodzaje okna pytania i znaczenie (tone) notatki z tekstem, od którego motyw bierze kolor
// i rysunek.
var questionKinds = map[string]string{"info": "info", "warning": "warning", "error": "danger", "question": "neutral", "delete": "warning"}

// withDefaults: rodzaj "delete" uzupełnia to, czego program nie podał: pytanie, a przy zestawie "yesno" (także przy
// Reason) napisy zgody i odmowy (ADR 0040 pkt 25). Inne rodzaje zostają bez zmian.
func (q Question) withDefaults(loc locale) Question {
	if q.Kind != "delete" {
		return q
	}
	q.Text = cmp.Or(q.Text, loc.msg("delete-question"))
	if q.Answers == "" || q.Answers == "yesno" { // wybrany zestaw, np. "okcancel", zostaje przy swoich napisach
		q.Yes = cmp.Or(q.Yes, loc.msg("delete-yes"))
		q.No = cmp.Or(q.No, loc.msg("delete-no"))
	}
	return q
}

// consentIcon: ikona przycisku zgody; przy usuwaniu kosz, inaczej znaczek zatwierdzenia.
func (q Question) consentIcon() string {
	if q.Kind == "delete" {
		return "delete"
	}
	return "confirm"
}

// questionTone: znaczenie notatki okna pytania. Rodzaj pusty albo nieznany nie zostawia okna bez rysunku (ADR 0040
// pkt 21): komunikat z jednym przyciskiem to informacja, każde inne okno to pytanie.
func questionTone(kind string, answers int) string {
	if t, ok := questionKinds[kind]; ok {
		return t
	}
	if answers == 1 {
		return "info"
	}
	return "neutral"
}

// ask zadaje pytanie oknem Ask; skip to klucz zgody na stałe, pusty bez pola „Nie pokazuj więcej”. Bez App
// (podgląd, samo Bind) okna nie ma i odpowiedź to zgoda.
func (rt *Runtime) ask(q Question, skip string) bool { return rt.askThen(q, skip, nil) }

// askThen pyta jak ask; then, gdy nie jest nil, biegnie przy zgodzie jeszcze w zdarzeniu odpowiedzi, na stronie okna
// pytania (page), zanim procedura, która pyta, ruszy dalej. Wtedy askThen zwraca false: zgodę już obsłużono.
// Zgoda pytania zadanego wcześniej na stałe nie otwiera okna i zwraca true.
func (rt *Runtime) askThen(q Question, skip string, then func(page *Runtime)) bool {
	a, shown := rt.choose(q, skip, then)
	return a == ReplyYes && !(shown && then != nil)
}

// choose pokazuje okno pytania i oddaje odpowiedź; shown mówi, czy okno było (bez App i przy zgodzie na stałe
// go nie ma, a odpowiedź to zgoda). Przyciski stoją od zgody do bezpiecznej odpowiedzi, która jest ostatnia
// i domyślna (A1); porzucone okno to ta sama bezpieczna odpowiedź, a przy samym „OK” zgoda.
func (rt *Runtime) choose(q Question, skip string, then func(page *Runtime)) (a Reply, shown bool) {
	loc := rt.locale()
	q = q.withDefaults(loc)
	if q.Text == "" || rt.app == nil || rt.app.classes[askFormName] == nil {
		return ReplyYes, false
	}
	owner := rt.settingsOwner()
	if skip != "" && rt.app.skipped(owner, skip) {
		return ReplyYes, false
	}
	yes, no, cancel := loc.msg("yes"), loc.msg("no"), loc.msg("browse-cancel")
	if q.Answers == "okcancel" || q.Answers == "ok" {
		yes, no = "OK", cancel
	}
	yes, no, cancel = cmp.Or(q.Yes, yes), cmp.Or(q.No, no), cmp.Or(q.Cancel, cancel)
	var answers, icons []string // od bezpiecznej (A1, domyślna) do zgody; ikony według roli (ADR 0040 pkt 22)
	safe := ReplyNo
	consent := q.consentIcon()
	switch q.Answers {
	case "ok":
		answers, icons, safe = []string{yes}, []string{"confirm"}, ReplyYes
	case "yesnocancel":
		answers, icons, safe = []string{cancel, no, yes}, []string{"undo", "cancel", consent}, ReplyCancel
	default:
		answers, icons = []string{no, yes}, []string{"cancel", consent}
	}
	seen := map[string]bool{}
	for _, t := range answers {
		if seen[t] { // odpowiedź to tekst przycisku: dwóch jednakowych nie da się rozróżnić
			return safe, false
		}
		seen[t] = true
	}
	f := &askForm{Question: Note{Text: q.Text}, Subject: Note{Text: q.Subject}, answers: answers, icons: icons, skippable: skip != "", skipText: loc.msg("ask-skip"),
		title: q.Title, tone: questionTone(q.Kind, len(answers))}
	f.then = func(page *Runtime, answer string) {
		if answer != yes {
			return
		}
		if skip != "" && f.Skip.Value {
			rt.app.skip(owner, skip) // od razu: yes może zakończyć program
		}
		if then != nil {
			then(page)
		}
	}
	switch rt.showModal(askFormName, []any{f}) {
	case yes:
		return ReplyYes, true
	case no:
		if q.Answers != "ok" {
			return ReplyNo, true
		}
	case cancel:
		if q.Answers == "yesnocancel" {
			return ReplyCancel, true
		}
	}
	return safe, true
}

// confirmed mówi, czy czynność może iść dalej: bez atrybutu tak; z nim decyduje użytkownik w oknie z odpowiedziami
// „Tak” i „Nie” albo wybranymi (domyślnie odmowa, żeby Enter nie potwierdzał odruchowo). Bez App (podgląd, samo
// Bind) okna nie ma i czynność idzie bez pytania. Pytanie, na które właściciel zgodził się na stałe, nie pada.
func (rt *Runtime) confirmed(n *Node, key string) bool { return rt.confirmedAbout(n, key, "") }

// confirmedAbout pyta jak confirmed i pokazuje pod pytaniem, czego ono dotyczy (subject, np. nazwę usuwanego
// pliku), bo tekst pytania z pliku tego nie wie: pada, zanim program cokolwiek dostanie (ADR 0040 pkt 20).
// Klucz zgody na stałe od subject nie zależy.
func (rt *Runtime) confirmedAbout(n *Node, key, subject string) bool {
	if _, ok := n.attrs[key]; !ok {
		return true
	}
	q, skip := rt.question(n, key)
	q.Subject = subject
	return rt.ask(q, skip)
}

// question czyta pytanie z atrybutów elementu; skip to klucz zgody na stałe albo "" bez confirmskip.
func (rt *Runtime) question(n *Node, key string) (q Question, skip string) {
	q = Question{Answers: n.attrs["confirmanswers"].Raw, Kind: "question"}
	if key == "confirmdelete" {
		q.Kind = "delete" // ton ostrzeżenia: usunięcia nie cofnie żadne „Wstecz” (ADR 0040 pkt 21, 25)
	}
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
		rt.showModal(askFormName, []any{&askForm{Question: Note{Text: rt.locale().msg("asked-again")}, answers: []string{"OK"}, tone: "info"}})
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
