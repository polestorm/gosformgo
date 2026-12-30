package sform

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// Confirmation question (ADR 0040): confirm="…" on what is clicked (button, menu item, toolbar button),
// confirmdelete="…" on the file list and the grid, before deleting. The library asks, with the Ask window, before
// it calls anything of the program, so the program (in Go or in a scripting language) needs no code for it.
//
// confirmskip="true" (ADR 0040 points 6–9) adds to the window the field „Nie pokazuj więcej tego komunikatu”
// ("Do not show this message again"): checked together with „Tak” ("Yes") it remembers the owner's consent in the
// application settings (App.Settings, key appSettings), and the askagain action or Window.AskAgain restores all
// the questions.

// Answers (ADR 0040 points 12–14): confirmanswers chooses a pair from the program's language (yesno by default,
// okcancel), and confirmyes and confirmno give an own text of the consent or the refusal, each separately. The
// default stays the refusal.

// confirmOptions are the attributes that make sense only with a question.
var confirmOptions = map[string]attrSpec{
	"confirmskip": boolLit, "confirmanswers": enum("yesno", "okcancel"), "confirmyes": textRef, "confirmno": textRef,
}

// confirmAttrs are the attributes of the question before a click; confirmDeleteAttrs before deletion.
var (
	confirmAttrs       = attrs(map[string]attrSpec{"confirm": textRef}, confirmOptions)
	confirmDeleteAttrs = attrs(map[string]attrSpec{"confirmdelete": textRef}, confirmOptions)
)

// askAgainAction is the standard action that the library performs itself: it restores the questions skipped by
// the owner. The program does not get it in Action.
const askAgainAction = "askagain"

// checkConfirm: the question options make sense only with a question, and consent and refusal must differ, because
// the answer is the text of the chosen button.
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

// questionKinds are the kinds of question window and the meaning (tone) of the note with the text, from which the
// theme takes the colour and the picture.
var questionKinds = map[string]string{"info": "info", "warning": "warning", "error": "danger", "question": "neutral", "delete": "warning"}

// withDefaults: the kind "delete" fills in what the program did not give: the question, and with the set "yesno"
// (also with Reason) the texts of consent and refusal (ADR 0040 point 25). Other kinds stay unchanged.
func (q Question) withDefaults(loc locale) Question {
	if q.Kind != "delete" {
		return q
	}
	q.Text = cmp.Or(q.Text, loc.msg("delete-question"))
	if q.Answers == "" || q.Answers == "yesno" { // a chosen set, e.g. "okcancel", stays with its own texts
		q.Yes = cmp.Or(q.Yes, loc.msg("delete-yes"))
		q.No = cmp.Or(q.No, loc.msg("delete-no"))
	}
	return q
}

// consentIcon: the icon of the consent button; a bin for deletion, otherwise the confirm mark.
func (q Question) consentIcon() string {
	if q.Kind == "delete" {
		return "delete"
	}
	return "confirm"
}

// questionTone: the meaning of the question window's note. An empty or unknown kind does not leave the window
// without a picture (ADR 0040 point 21): a message with one button is information, every other window a question.
func questionTone(kind string, answers int) string {
	if t, ok := questionKinds[kind]; ok {
		return t
	}
	if answers == 1 {
		return "info"
	}
	return "neutral"
}

// ask asks a question with the Ask window; skip is the key of permanent consent, empty without the field
// „Nie pokazuj więcej” ("Do not show again"). Without App (preview, Bind alone) there is no window and the answer
// is consent.
func (rt *Runtime) ask(q Question, skip string) bool { return rt.askThen(q, skip, nil) }

// askThen asks like ask; then, when not nil, runs on consent still in the answer event, on the page of the question
// window (page), before the procedure that asks continues. Then askThen returns false: the consent was already
// handled. Consent to a question given earlier for good opens no window and returns true.
func (rt *Runtime) askThen(q Question, skip string, then func(page *Runtime)) bool {
	a, shown := rt.choose(q, skip, then)
	return a == ReplyYes && !(shown && then != nil)
}

// choose shows the question window and returns the answer; shown says whether there was a window (without App and
// with permanent consent there is none, and the answer is consent). The buttons stand from the consent to the safe
// answer, which is the last one and the default (A1); an abandoned window is the same safe answer, and with a lone
// "OK" consent.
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
	var answers, icons []string // from the safe one (A1, the default) to the consent; icons by role (ADR 0040 point 22)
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
		if seen[t] { // the answer is the button's text: two identical ones cannot be told apart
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
			rt.app.skip(owner, skip) // at once: yes may end the program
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

// confirmed says whether the action may go on: without the attribute yes; with it the user decides in a window with the
// answers „Tak” ("Yes") and „Nie” ("No") or chosen ones (refusal by default, so that Enter does not confirm by reflex).
// Without App (preview, Bind alone) there is no window and the action goes without a question. A question the owner
// agreed to for good is not asked.
func (rt *Runtime) confirmed(n *Node, key string) bool { return rt.confirmedAbout(n, key, "") }

// confirmedAbout asks like confirmed and shows under the question what it is about (subject, e.g. the name of the
// file being deleted), because the question text from the file does not know it: it is asked before the program
// gets anything (ADR 0040 point 20). The key of permanent consent does not depend on subject.
func (rt *Runtime) confirmedAbout(n *Node, key, subject string) bool {
	if _, ok := n.attrs[key]; !ok {
		return true
	}
	q, skip := rt.question(n, key)
	q.Subject = subject
	return rt.ask(q, skip)
}

// question reads the question from the element's attributes; skip is the key of permanent consent or "" without
// confirmskip.
func (rt *Runtime) question(n *Node, key string) (q Question, skip string) {
	q = Question{Answers: n.attrs["confirmanswers"].Raw, Kind: "question"}
	if key == "confirmdelete" {
		q.Kind = "delete" // warning tone: no "Back" undoes a deletion (ADR 0040 points 21, 25)
	}
	q.Text, _ = rt.textProp(n, key)
	q.Yes, _ = rt.textProp(n, "confirmyes")
	q.No, _ = rt.textProp(n, "confirmno")
	if n.attrs["confirmskip"].Raw == "true" {
		skip = rt.questionKey(n, key)
	}
	return q, skip
}

// askedAgain: the askagain action restores the questions and says so briefly with a window with "OK".
func (rt *Runtime) askedAgain() {
	if rt.app == nil { // without App (preview, Bind alone) there is nothing to restore
		return
	}
	rt.app.AskAgain(rt.settingsOwner())
	if rt.app.classes[askFormName] != nil {
		rt.showModal(askFormName, []any{&askForm{Question: Note{Text: rt.locale().msg("asked-again")}, answers: []string{"OK"}, tone: "info"}})
	}
}

// questionKey: a question is the form, the element (its name; an element without a name stands under an empty
// one), the kind of question and how the question and answers are written in the file. Text in braces is the name
// of a program field, not a value, so consent does not depend on what the program puts in; a change of the fixed
// text of the question or the answers in the file is a different question and is asked anew. The answers enter the
// key only when the file gives them, so consents from before point 12 stay valid.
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
