package sform

import (
	"reflect"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

// Control is the state every named control and container has on the program side. An attribute written
// in braces in the form file is computed by the program on every refresh; the field is then ignored.
type Control struct {
	Visible  bool
	Enabled  bool
	ReadOnly bool
	Error    string // shown next to the control; empty means no error

	own   string // message set by the library; when Error differs, it belongs to the program
	focus int64  // order of the last SetFocus; 0: nobody asked for the cursor

	rt  *Runtime // the window the control stands in (Set, Get)
	key string
}

var focusOrder atomic.Int64

// SetFocus moves the cursor to the control when the running procedure ends, like SetFocus in Delphi. The
// last call wins; a control that is hidden or disabled by then does not get it. The control that has the
// cursor when the form opens is named in the form file: <form focus="Name">.
func (c *Control) SetFocus() { c.focus = focusOrder.Add(1) }

// Panel is the program side of a named container.
type Panel struct {
	Control
}

// binding is the pointers to the state of one named control in the program's struct.
type binding struct {
	ctl   *Control
	text  *string
	check *bool
	ext   any // what the element keeps for itself

	// A control whose value is not plain text converts it to text and back itself.
	// set returns whether the value changed and whether the page shows something other than what the program now
	// accepted.
	get func(n *Node, loc locale) string
	set func(n *Node, raw string, loc locale) (changed, redraw bool)
	// fit adjusts a value set by the program to the field (e.g. a number to its places) before drawing.
	fit func(n *Node)
}

// control gives the Control from the type of the control that embeds it; through embedding the method is on every
// such type, so bindCtl and bindExt bind the field without reflection.
func (c *Control) control() *Control { return c }

// controlType is a pointer to a control type T with an embedded Control.
type controlType[T any] interface {
	*T
	control() *Control
}

// bindCtl binds the field of a control that holds nothing besides Control.
func bindCtl[T any, P controlType[T]](field any) *binding { return &binding{ctl: field.(P).control()} }

// bindExt binds the field of a control that holds its own state: ext is the field itself.
func bindExt[T any, P controlType[T]](field any) *binding {
	p := field.(P)
	return &binding{ctl: p.control(), ext: p}
}

// locale is the language of the window: the writing of numbers and the library's messages depend on it.
type locale struct {
	lang  string
	dates string           // date layout from the program settings; empty means the custom of the language
	now   func() time.Time // the window's current moment; nil means the clock
}

// today is the moment from which deadlines count.
func (l locale) today() time.Time {
	if l.now != nil {
		return l.now()
	}
	return clock()
}

// The customary writing of dates in the languages; the others get the ISO form.
var dateLayouts = map[string]string{"pl": "02.01.2006", "de": "02.01.2006", "cs": "02.01.2006", "sk": "02.01.2006",
	"fr": "02/01/2006", "es": "02/01/2006", "it": "02/01/2006"}

func (l locale) dateLayout() string {
	switch {
	case l.dates != "":
		return l.dates
	case dateLayouts[l.lang] != "":
		return dateLayouts[l.lang]
	}
	return "2006-01-02"
}

// date writes a date as the user sees it in text; the time is there when the value has it.
func (l locale) date(t time.Time) string {
	switch {
	case t.IsZero():
		return ""
	case t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0:
		return t.Format(l.dateLayout())
	}
	return t.Format(l.dateLayout() + " 15:04")
}

// numberSigns: the decimal sign and the thousands separator of the language. A working list; eventually a program
// setting (ADR 0004 point 20). The space is non-breaking, so that a number does not break across two lines.
var numberSigns = map[string][2]string{
	"en": {".", ","}, "pl": {",", "\u00a0"}, "de": {",", "."}, "fr": {",", "\u202f"}, "es": {",", "."}, "it": {",", "."},
	"cs": {",", "\u00a0"}, "sk": {",", "\u00a0"},
}

func (l locale) signs() (point, group string) {
	if s, ok := numberSigns[l.lang]; ok {
		return s[0], s[1]
	}
	return ".", "\u00a0"
}

// number turns the form with a point into the form in the window's language, without a thousands separator.
func (l locale) number(s string) string {
	point, _ := l.signs()
	return strings.Replace(s, ".", point, 1)
}

// grouped is number with a thousands separator.
func (l locale) grouped(s string) string {
	point, group := l.signs()
	whole, frac, has := strings.Cut(s, ".")
	sign := ""
	if strings.HasPrefix(whole, "-") {
		sign, whole = "-", whole[1:]
	}
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + group + whole[i:]
	}
	if has {
		frac = point + frac
	}
	return sign + whole + frac
}

var thousands = regexp.MustCompile(`^[-+]?[0-9]{1,3}([.,][0-9]{3})+$`)

// decimal reads a number typed by the user. It accepts spaces, the point and the comma in every language, but the
// sign that separates thousands in the window's language, standing as in a thousands grouping, is a separator:
// 1,234 is 1234 in an English window, and 1,234 in a Polish one.
func (l locale) decimal(text string) (Decimal, error) {
	text = strings.TrimSpace(text)
	point, group := l.signs()
	whole, frac, has := strings.Cut(text, point)
	if thousands.MatchString(whole) && strings.Trim(whole, "+-0123456789"+group) == "" {
		text = strings.ReplaceAll(whole, group, "")
		if has {
			text += "." + frac
		}
	}
	return ParseDecimal(text)
}

// The seed of the library's message catalogue (ADR 0005 point 26).
var messages = map[string]map[string]string{
	"en": {"bad-number": "Enter a number", "bad-file-type": "Choose a file of type: ", "stop": "Stop",
		"gone": "This form was closed after a long time without use, or the program was started again. Data that was not saved is lost.",
		"home": "Back to the start", "too-many": "Too many open forms. Close one and try again.",
		"other-window": "This form is open in another window.", "use-here": "Use here",
		"expires": "This form will soon be closed because it is not being used.", "extend": "Keep it open",
		"no-script": "This page needs JavaScript. Allow scripts for this address, then reload the page.", "start-over": "Start over", "discard": "Discard what was entered?", "yes": "Yes", "no": "No", "delete-question": "Delete?", "delete-yes": "Delete", "delete-no": "Keep", "reason": "Reason", "ask-skip": "Don't show this message again", "asked-again": "Skipped questions will be asked again.",
		"cannot-open": "The form cannot be opened", "no-rows": "No rows", "cell-yes": "yes", "cell-no": "no", "actions": "Actions", "of": "of",
		"prev-page": "Previous page", "next-page": "Next page",
		"add-row": "Add", "edit-row": "Edit", "save-row": "Save", "cancel-row": "Cancel", "delete-row": "Delete", "required-cell": "Fill in this field", "required-check": "Tick this field", "required-item": "Choose at least one item",
		"min": "At least %s", "max": "At most %s", "min-date": "Not before %s", "max-date": "Not after %s", "too-long": "At most %d characters",
		"bad-email": "This is not an e-mail address", "bad-iban": "This account number is not valid. It starts with the country letters, such as PL", "bad-nip": "This NIP is not valid",
		"bad-pesel": "This PESEL is not valid", "bad-phone": "This is not a phone number", "bad-postal-code-pl": "Enter a postal code such as 00-950", "bad-regon": "This REGON is not valid",
		"month-1": "January", "month-2": "February", "month-3": "March", "month-4": "April", "month-5": "May", "month-6": "June", "month-7": "July", "month-8": "August", "month-9": "September", "month-10": "October", "month-11": "November", "month-12": "December",
		"weekday-1": "Mon", "weekday-2": "Tue", "weekday-3": "Wed", "weekday-4": "Thu", "weekday-5": "Fri", "weekday-6": "Sat", "weekday-7": "Sun",
		"prev-month": "Previous month", "next-month": "Next month", "today": "Today",
		"lookup-none": "Nothing found", "lookup-all": "Show all (%d)…", "browse-title": "Choose", "browse-choose": "Choose", "browse-cancel": "Cancel", "browse-clear": "Clear the choice", "browse-open": "Browse all (Ctrl+Enter)", "no-files": "No files", "no-preview": "This file cannot be shown here.", "open-file": "Open", "download": "Download", "full-size": "Full size", "turn": "Turn", "add-files": "Add files", "choose-file": "Choose a file", "copy-text": "Copy as text", "copy-value": "Copy", "app-name": "Application", "app-closed": "The application was closed. Data that was not saved is lost.", "app-closed-window": "The application was closed. You can close this window.", "theme": "Look", "quit": "Close the application", "theme-system": "As in the system", "theme-light": "Light", "theme-dark": "Dark", "debug": "Debug log", "menu": "Menu", "tools": "Tools", "split": "Divider between the parts", "status": "Status bar", "copied": "Copied", "copy-select": "Copy the selected text with Ctrl+C (Cmd+C on a Mac).", "close-copy": "Close",
		"check-all": "Tick all rows", "check-row": "Tick this row",
		"summary-sum": "Sum", "summary-count": "Count", "summary-min": "Min", "summary-max": "Max", "summary-avg": "Average",
		"md-tools": "Formatting", "md-heading": "Heading", "md-bold": "Bold", "md-italic": "Italic", "md-strike": "Strikethrough", "md-bullets": "Bulleted list", "md-numbers": "Numbered list", "md-tasks": "Task list", "md-quote": "Quote", "md-code": "Code", "md-link": "Link", "md-preview": "Preview", "md-source": "Source", "md-untouched": "The selection includes a framed part, which can be changed only in the source. Leave it out of the selection.", "md-framed": "This part can be changed only in the source. Backspace removes all of it.", "md-in-code": "A code block has no formatting: an asterisk in code is an ordinary character.", "md-dropped": "Not pasted:", "md-one-block": "A link stays within one paragraph. Select a shorter part.", "md-link-text": "Text", "md-link-address": "Address", "md-link-remove": "Remove link", "md-link-bad": "This is not a web or e-mail address. Examples: https://example.com, anna@example.com.", "md-images": "images", "md-comments": "comments", "md-numbers-changed": "List numbers may differ from the original: the editor counts 1, 2, 3.",
		"links": "Related records", "no-links": "No related records", "add-link": "Add a related record", "lifecycle": "Workflow", "moves": "Next steps", "diff": "Changes", "no-diff": "No changes", "diff-old": "Before", "diff-new": "After",
		"due-today": "due today", "due-tomorrow": "due tomorrow", "due-in": "due in %d days", "due-late-one": "1 day overdue", "due-late": "%d days overdue",
		"history": "History", "no-entries": "Nothing has happened yet", "older": "Earlier", "sign": "Sign", "sign-again": "Sign again", "not-signed": "Not signed", "missing-signature": "A signature is missing", "signature-void": "The signature is no longer valid, the content has changed",
		"answer-yes": "Yes", "answer-no": "No", "answer-na": "Not applicable", "comment": "Comment", "answered": "Answered", "missing-value": "Questions without an answer: %d.", "missing-comment": "Answers that need a comment: %d.",
		"step": "Step", "step-of": "of", "wizard-back": "Back", "wizard-next": "Next", "wizard-finish": "Finish", "wizard-cancel": "Cancel",
		"tiles": "Indicators", "trend-up": "rising", "trend-down": "falling",
		"chart": "Chart", "chart-lower": "Lower limit", "chart-center": "Center line", "chart-upper": "Upper limit", "chart-out": "(outside the limits)",
		"comments": "Comments", "no-comments": "No comments yet", "add-comment": "Add comment", "comment-draft": "New comment", "resolve": "Mark as resolved", "resolved": "Resolved",
		"problem": "Problem", "why": "Why?", "root-cause": "Root cause",
		"measure-feature": "Characteristic", "measure-required": "Requirement", "measure-result": "Result", "measure-verdict": "Assessment",
		"measure-ok": "Within limits", "measure-low": "Below the lower limit", "measure-high": "Above the upper limit", "measured": "Measured",
		"measure-out": "outside the limits", "measure-bad": "Results that are not a number: %d.", "measure-missing": "Characteristics without a result: %d.",
		"not-chosen": "not chosen", "stages": "Stages", "stage-done": "done", "stage-skipped": "skipped", "choose-date": "Choose", "now": "Now", "clear": "Clear", "hour": "hour", "minute": "min", "prev-year": "Previous year", "next-year": "Next year", "earlier": "earlier", "later": "later",
		"columns": "Columns", "columns-before": "Earlier columns", "columns-after": "More columns", "search": "Search", "available": "Available", "chosen": "Chosen", "choose-item": "Add to the chosen ones", "drop-item": "Remove from the chosen ones", "move-up": "Move up", "move-down": "Move down", "pin": "Remember this view", "spelling": "Check spelling", "md-spelling": "Check spelling in this field", "defaults": "Default settings",
		"filter": "Filter", "filter-to": "Up to", "condition": "Condition", "filter-clear": "Clear filters", "any": "all",
		"bad-date":    "Enter a date",
		"op-contains": "contains", "op-notcontains": "does not contain", "op-eq": "equals", "op-ne": "is not",
		"op-starts": "starts with", "op-ends": "ends with", "op-between": "from–to", "op-empty": "empty", "op-notempty": "not empty", "sign-in": "Sign in to use this program."},
	"pl": {"bad-number": "Wpisz liczbę", "bad-file-type": "Wybierz plik typu: ", "stop": "Przerwij",
		"gone": "Ten formularz został zamknięty po dłuższej bezczynności albo program uruchomiono ponownie. Niezapisane dane nie zostały zachowane.",
		"home": "Wróć do początku", "too-many": "Za dużo otwartych formularzy. Zamknij któryś i spróbuj ponownie.",
		"other-window": "Formularz jest otwarty w innym oknie.", "use-here": "Użyj tutaj",
		"expires": "Formularz zostanie wkrótce zamknięty z powodu bezczynności.", "extend": "Przedłuż",
		"no-script": "Ta strona potrzebuje JavaScriptu. Zezwól na skrypty dla tego adresu, a potem odśwież stronę.", "start-over": "Od nowa", "discard": "Odrzucić wpisane dane?", "yes": "Tak", "no": "Nie", "delete-question": "Czy usunąć?", "delete-yes": "Usuń", "delete-no": "Zostaw", "reason": "Powód", "ask-skip": "Nie pokazuj więcej tego komunikatu", "asked-again": "Pominięte pytania znów będą zadawane.",
		"cannot-open": "Nie można otworzyć formularza", "no-rows": "Brak wierszy", "cell-yes": "tak", "cell-no": "nie", "actions": "Akcje", "of": "z",
		"prev-page": "Poprzednia strona", "next-page": "Następna strona",
		"add-row": "Dodaj", "edit-row": "Edytuj", "save-row": "Zatwierdź", "cancel-row": "Anuluj", "delete-row": "Usuń", "required-cell": "Wypełnij to pole", "required-check": "Zaznacz to pole", "required-item": "Wybierz co najmniej jedną pozycję",
		"min": "Co najmniej %s", "max": "Najwyżej %s", "min-date": "Nie wcześniej niż %s", "max-date": "Nie później niż %s", "too-long": "Najwięcej znaków: %d",
		"bad-email": "To nie jest adres e-mail", "bad-iban": "Nieprawidłowy numer rachunku. Zaczyna się od liter kraju, np. PL", "bad-nip": "Nieprawidłowy NIP",
		"bad-pesel": "Nieprawidłowy PESEL", "bad-phone": "To nie jest numer telefonu", "bad-postal-code-pl": "Wpisz kod pocztowy, np. 00-950", "bad-regon": "Nieprawidłowy REGON",
		"month-1": "styczeń", "month-2": "luty", "month-3": "marzec", "month-4": "kwiecień", "month-5": "maj", "month-6": "czerwiec", "month-7": "lipiec", "month-8": "sierpień", "month-9": "wrzesień", "month-10": "październik", "month-11": "listopad", "month-12": "grudzień",
		"weekday-1": "pon.", "weekday-2": "wt.", "weekday-3": "śr.", "weekday-4": "czw.", "weekday-5": "pt.", "weekday-6": "sob.", "weekday-7": "niedz.",
		"prev-month": "Poprzedni miesiąc", "next-month": "Następny miesiąc", "today": "Dziś",
		"lookup-none": "Nic nie znaleziono", "lookup-all": "Pokaż wszystkie (%d)…", "browse-title": "Wybór", "browse-choose": "Wybierz", "browse-cancel": "Anuluj", "browse-clear": "Wyczyść wybór", "browse-open": "Przeglądaj wszystkie (Ctrl+Enter)", "no-files": "Brak plików", "no-preview": "Tego pliku nie można tu pokazać.", "open-file": "Otwórz", "download": "Pobierz", "full-size": "Pełny rozmiar", "turn": "Obróć", "add-files": "Dodaj pliki", "choose-file": "Wybierz plik", "copy-text": "Kopiuj jako tekst", "copy-value": "Kopiuj", "app-name": "Aplikacja", "app-closed": "Aplikacja została zamknięta. Dane, których nie zapisano, przepadły.", "app-closed-window": "Aplikacja została zamknięta. Możesz zamknąć to okno.", "theme": "Styl", "quit": "Zamknij aplikację", "theme-system": "Jak w systemie", "theme-light": "Jasny", "theme-dark": "Ciemny", "debug": "Dziennik debugowania", "menu": "Menu", "tools": "Narzędzia", "split": "Granica między częściami", "status": "Pasek stanu", "copied": "Skopiowano", "copy-select": "Zaznaczony tekst skopiuj skrótem Ctrl+C (na Macu Cmd+C).", "close-copy": "Zamknij",
		"check-all": "Zaznacz wszystkie wiersze", "check-row": "Zaznacz ten wiersz",
		"summary-sum": "Suma", "summary-count": "Liczba", "summary-min": "Min", "summary-max": "Maks", "summary-avg": "Średnia",
		"md-tools": "Formatowanie", "md-heading": "Nagłówek", "md-bold": "Pogrubienie", "md-italic": "Kursywa", "md-strike": "Przekreślenie", "md-bullets": "Lista punktowana", "md-numbers": "Lista numerowana", "md-tasks": "Lista zadań", "md-quote": "Cytat", "md-code": "Kod", "md-link": "Odnośnik", "md-preview": "Podgląd", "md-source": "Źródło", "md-untouched": "Zaznaczenie obejmuje fragment w ramce, który można zmienić tylko w źródle. Zaznacz tekst bez ramki.", "md-framed": "Ten fragment można zmienić tylko w źródle. Backspace usuwa go w całości.", "md-in-code": "W bloku kodu nie ma formatowania: gwiazdka jest tam zwykłym znakiem.", "md-dropped": "Nie wklejono:", "md-one-block": "Odnośnik mieści się w jednym akapicie. Zaznacz krótszy fragment.", "md-link-text": "Tekst", "md-link-address": "Adres", "md-link-remove": "Usuń odnośnik", "md-link-bad": "To nie jest adres strony ani poczty. Przykłady: https://example.com, anna@example.com.", "md-images": "obrazki", "md-comments": "komentarze", "md-numbers-changed": "Numery listy mogą być inne niż w oryginale: edytor liczy 1, 2, 3.",
		"links": "Powiązane zapisy", "no-links": "Brak powiązanych zapisów", "add-link": "Dodaj powiązanie", "lifecycle": "Obieg", "moves": "Następne kroki", "diff": "Zmiany", "no-diff": "Bez zmian", "diff-old": "Przed zmianą", "diff-new": "Po zmianie",
		"due-today": "termin dziś", "due-tomorrow": "termin jutro", "due-in": "za %d dni", "due-late-one": "po terminie 1 dzień", "due-late": "po terminie %d dni",
		"history": "Historia", "no-entries": "Brak wpisów", "older": "Wcześniejsze", "sign": "Podpisz", "sign-again": "Podpisz ponownie", "not-signed": "Niepodpisane", "missing-signature": "Brakuje podpisu", "signature-void": "Podpis jest nieważny, bo zmieniono",
		"answer-yes": "Tak", "answer-no": "Nie", "answer-na": "Nie dotyczy", "comment": "Komentarz", "answered": "Odpowiedzi", "missing-value": "Pytania bez odpowiedzi: %d.", "missing-comment": "Odpowiedzi, które wymagają komentarza: %d.",
		"step": "Krok", "step-of": "z", "wizard-back": "Wstecz", "wizard-next": "Dalej", "wizard-finish": "Zakończ", "wizard-cancel": "Anuluj",
		"tiles": "Wskaźniki", "trend-up": "rośnie", "trend-down": "maleje",
		"chart": "Wykres", "chart-lower": "Granica dolna", "chart-center": "Linia środkowa", "chart-upper": "Granica górna", "chart-out": "(poza granicami)",
		"comments": "Uwagi", "no-comments": "Nie ma jeszcze uwag", "add-comment": "Dodaj uwagę", "comment-draft": "Nowa uwaga", "resolve": "Oznacz jako załatwioną", "resolved": "Załatwiona",
		"problem": "Problem", "why": "Dlaczego?", "root-cause": "Przyczyna źródłowa",
		"measure-feature": "Cecha", "measure-required": "Wymaganie", "measure-result": "Wynik", "measure-verdict": "Ocena",
		"measure-ok": "W granicach", "measure-low": "Poniżej dolnej granicy", "measure-high": "Powyżej górnej granicy", "measured": "Zmierzono",
		"measure-out": "poza granicami", "measure-bad": "Wyniki, które nie są liczbą: %d.", "measure-missing": "Cechy bez wyniku: %d.",
		"not-chosen": "nie wybrano", "stages": "Etapy", "stage-done": "zakończony", "stage-skipped": "pominięty", "choose-date": "Wybierz", "now": "Teraz", "clear": "Wyczyść", "hour": "godz.", "minute": "min", "prev-year": "Poprzedni rok", "next-year": "Następny rok", "earlier": "wcześniej", "later": "później",
		"columns": "Kolumny", "columns-before": "Wcześniejsze kolumny", "columns-after": "Dalsze kolumny", "search": "Szukaj", "available": "Dostępne", "chosen": "Wybrane", "choose-item": "Dodaj do wybranych", "drop-item": "Usuń z wybranych", "move-up": "Przesuń wyżej", "move-down": "Przesuń niżej", "pin": "Zapamiętuj widok", "spelling": "Sprawdzaj pisownię", "md-spelling": "Sprawdzaj pisownię w tym polu", "defaults": "Ustawienia domyślne",
		"filter": "Filtr", "filter-to": "Do", "condition": "Warunek", "filter-clear": "Wyczyść filtry", "any": "wszystkie",
		"bad-date":    "Wpisz datę",
		"op-contains": "zawiera", "op-notcontains": "nie zawiera", "op-eq": "równe", "op-ne": "różne od",
		"op-starts": "zaczyna się od", "op-ends": "kończy się na", "op-between": "od–do", "op-empty": "puste", "op-notempty": "niepuste", "sign-in": "Zaloguj się, żeby używać programu."},
}

func (l locale) msg(code string) string {
	if m, ok := messages[l.lang][code]; ok {
		return m
	}
	return messages["en"][code]
}

// cellCodec describes the value of a control as a field of a row: the field type and the conversion to text and back.
// Without it the row field is text (or true/false with boolValue).
type cellCodec struct {
	typ    reflect.Type
	goName string // type name in the skeleton
	show   func(v reflect.Value, n *Node, loc locale) string
	read   func(raw string, n *Node, loc locale) (reflect.Value, bool)
	bad    string // message code for text that cannot be read; empty: the change is skipped
}

// initText and initBool set the initial value from the form file.
func initText(b *binding, n *Node, s staticState) { *b.text, _ = s.textProp(n, "value") }
func initBool(b *binding, n *Node, s staticState) { *b.check = s.boolProp(n, "value", false) }
