package sform

import (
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

// confirmAnswers: tekst zgody i odmowy w oknie pytania.
func (rt *Runtime) confirmAnswers(n *Node) (yes, no string) {
	loc := rt.locale()
	yes, no = loc.msg("yes"), loc.msg("no")
	if n.attrs["confirmanswers"].Raw == "okcancel" {
		yes, no = "OK", loc.msg("browse-cancel")
	}
	if text, _ := rt.textProp(n, "confirmyes"); text != "" {
		yes = text
	}
	if text, _ := rt.textProp(n, "confirmno"); text != "" {
		no = text
	}
	return yes, no
}

// confirmed mówi, czy czynność może iść dalej: bez atrybutu tak; z nim decyduje użytkownik w oknie z odpowiedziami
// „Tak” i „Nie” albo wybranymi (domyślnie odmowa, żeby Enter nie potwierdzał odruchowo). Bez App (podgląd, samo Bind) okna nie ma
// i czynność idzie bez pytania. Pytanie, na które właściciel zgodził się na stałe, nie pada.
func (rt *Runtime) confirmed(n *Node, key string) bool {
	if _, ok := n.attrs[key]; !ok || rt.app == nil || rt.app.classes[askFormName] == nil {
		return true
	}
	text, _ := rt.textProp(n, key)
	if text == "" {
		return true
	}
	skippable := n.attrs["confirmskip"].Raw == "true"
	question := rt.questionKey(n, key)
	owner := rt.settingsOwner()
	if skippable && rt.app.skipped(owner, question) {
		return true
	}
	yes, no := rt.confirmAnswers(n)
	f := &askForm{Question: Note{Text: text}, answers: []string{no, yes}, skippable: skippable, skipText: rt.locale().msg("ask-skip")}
	ok := yes != no && rt.showModal(askFormName, []any{f}) == yes
	if ok && skippable && f.Skip.Value {
		rt.app.skip(owner, question)
	}
	return ok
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
