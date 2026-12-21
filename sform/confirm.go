package sform

import (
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

// confirmAttrs to atrybuty pytania przed kliknięciem; confirmDeleteAttrs przed usunięciem.
var (
	confirmAttrs       = map[string]attrSpec{"confirm": textRef, "confirmskip": boolLit}
	confirmDeleteAttrs = map[string]attrSpec{"confirmdelete": textRef, "confirmskip": boolLit}
)

// askAgainAction to czynność standardowa, którą wykonuje sama biblioteka: przywraca pytania pominięte przez
// właściciela. Program nie dostaje jej w Action.
const askAgainAction = "askagain"

// checkConfirmSkip: pole „Nie pokazuj więcej” ma sens tylko przy pytaniu.
func (p *parser) checkConfirmSkip(n *Node) {
	if _, ok := n.attrs["confirmskip"]; !ok {
		return
	}
	_, ask := n.attrs["confirm"]
	_, del := n.attrs["confirmdelete"]
	if !ask && !del {
		p.fail(n.Line, CodeConflict, "confirmskip needs a question: confirm or confirmdelete")
	}
}

// confirmed mówi, czy czynność może iść dalej: bez atrybutu tak; z nim decyduje użytkownik w oknie z odpowiedziami
// „Tak” i „Nie” (domyślnie „Nie”, żeby Enter nie potwierdzał odruchowo). Bez App (podgląd, samo Bind) okna nie ma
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
	loc := rt.locale()
	yes := loc.msg("yes")
	f := &askForm{Question: Note{Text: text}, answers: []string{loc.msg("no"), yes}, skippable: skippable, skipText: loc.msg("ask-skip")}
	ok := rt.showModal(askFormName, []any{f}) == yes
	if ok && skippable && f.Skip.Value {
		rt.app.skip(owner, question)
	}
	return ok
}

// questionKey: pytanie to formularz, element (nazwa; element bez nazwy stoi pod pustą), rodzaj pytania i zapis
// pytania w pliku. Tekst w klamrach to nazwa pola programu, nie wartość, więc zgoda nie zależy od tego, co program
// wstawia; zmiana stałego tekstu w pliku to inne pytanie i pada od nowa.
func (rt *Runtime) questionKey(n *Node, key string) string {
	return strings.Join([]string{rt.formName(), n.attrs["name"].Raw, key, n.attrs[key].Raw}, "\x1f")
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
