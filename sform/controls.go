package sform

import (
	"reflect"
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

	own   string // komunikat, który ustawiła biblioteka; gdy Error jest inny, należy do programu
	focus int64  // kolejność ostatniego SetFocus; 0: nikt nie prosił o kursor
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

// binding to wskaźniki do stanu jednej nazwanej kontrolki w strukturze programu.
type binding struct {
	ctl   *Control
	text  *string
	check *bool
	ext   any // to, co element trzyma dla siebie

	// Kontrolka, której wartość nie jest zwykłym tekstem, sama zamienia ją na tekst i z powrotem.
	// set zwraca, czy wartość się zmieniła i czy strona pokazuje co innego, niż program teraz przyjął.
	get func(n *Node, loc locale) string
	set func(n *Node, raw string, loc locale) (changed, redraw bool)
}

// locale to język okna: od niego zależy zapis liczb i komunikaty biblioteki.
type locale struct {
	lang  string
	dates string // układ daty z ustawień programu; pusty znaczy zwyczaj języka
}

// Zwyczajowy zapis daty w językach; pozostałe dostają zapis ISO.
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

// date zapisuje datę tak, jak widzi ją użytkownik w tekście; godzina jest wtedy, gdy wartość ją ma.
func (l locale) date(t time.Time) string {
	switch {
	case t.IsZero():
		return ""
	case t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0:
		return t.Format(l.dateLayout())
	}
	return t.Format(l.dateLayout() + " 15:04")
}

// Języki z przecinkiem dziesiętnym. Lista robocza; docelowo ustawienie programu (ADR 0004 pkt 20).
var commaLangs = map[string]bool{"pl": true, "de": true, "fr": true, "es": true, "it": true, "cs": true, "sk": true}

func (l locale) number(s string) string {
	if commaLangs[l.lang] {
		return strings.Replace(s, ".", ",", 1)
	}
	return s
}

// Zalążek katalogu komunikatów biblioteki (ADR 0005 pkt 26).
var messages = map[string]map[string]string{
	"en": {"bad-number": "Enter a number", "bad-file-type": "Choose a file of type: ", "stop": "Stop",
		"gone": "This form was closed after a long time without use, or the program was started again. Data that was not saved is lost.",
		"home": "Back to the start", "too-many": "Too many open forms. Close one and try again.",
		"other-window": "This form is open in another window.", "use-here": "Use here",
		"expires": "This form will soon be closed because it is not being used.", "extend": "Keep it open",
		"start-over": "Start over", "discard": "Discard what was entered?", "yes": "Yes", "no": "No",
		"cannot-open": "The form cannot be opened", "no-rows": "No rows", "cell-yes": "yes", "cell-no": "no", "actions": "Actions", "of": "of",
		"prev-page": "Previous page", "next-page": "Next page",
		"add-row": "Add", "edit-row": "Edit", "save-row": "Save", "cancel-row": "Cancel", "delete-row": "Delete", "required-cell": "Fill in this field", "required-check": "Tick this field", "required-item": "Choose at least one item",
		"min": "At least %s", "max": "At most %s", "min-date": "Not before %s", "max-date": "Not after %s", "too-long": "At most %d characters",
		"bad-email": "This is not an e-mail address", "bad-iban": "This account number is not valid. It starts with the country letters, such as PL", "bad-nip": "This NIP is not valid",
		"bad-pesel": "This PESEL is not valid", "bad-phone": "This is not a phone number", "bad-postal-code-pl": "Enter a postal code such as 00-950", "bad-regon": "This REGON is not valid",
		"month-1": "January", "month-2": "February", "month-3": "March", "month-4": "April", "month-5": "May", "month-6": "June", "month-7": "July", "month-8": "August", "month-9": "September", "month-10": "October", "month-11": "November", "month-12": "December",
		"weekday-1": "Mon", "weekday-2": "Tue", "weekday-3": "Wed", "weekday-4": "Thu", "weekday-5": "Fri", "weekday-6": "Sat", "weekday-7": "Sun",
		"prev-month": "Previous month", "next-month": "Next month", "today": "Today",
		"lookup-none": "Nothing found", "no-files": "No files", "add-files": "Add files",
		"check-all": "Tick all rows", "check-row": "Tick this row",
		"summary-sum": "Sum", "summary-count": "Count", "summary-min": "Min", "summary-max": "Max", "summary-avg": "Average",
		"columns": "Columns", "search": "Search", "available": "Available", "chosen": "Chosen", "choose-item": "Add to the chosen ones", "drop-item": "Remove from the chosen ones", "move-up": "Move up", "move-down": "Move down", "pin": "Remember this view", "defaults": "Default settings",
		"filter": "Filter", "filter-to": "Up to", "condition": "Condition", "filter-clear": "Clear filters", "any": "all",
		"bad-date":    "Enter a date",
		"op-contains": "contains", "op-notcontains": "does not contain", "op-eq": "equals", "op-ne": "is not",
		"op-starts": "starts with", "op-ends": "ends with", "op-between": "from–to", "op-empty": "empty", "op-notempty": "not empty", "sign-in": "Sign in to use this program."},
	"pl": {"bad-number": "Wpisz liczbę", "bad-file-type": "Wybierz plik typu: ", "stop": "Przerwij",
		"gone": "Ten formularz został zamknięty po dłuższej bezczynności albo program uruchomiono ponownie. Niezapisane dane nie zostały zachowane.",
		"home": "Wróć do początku", "too-many": "Za dużo otwartych formularzy. Zamknij któryś i spróbuj ponownie.",
		"other-window": "Formularz jest otwarty w innym oknie.", "use-here": "Użyj tutaj",
		"expires": "Formularz zostanie wkrótce zamknięty z powodu bezczynności.", "extend": "Przedłuż",
		"start-over": "Od nowa", "discard": "Odrzucić wpisane dane?", "yes": "Tak", "no": "Nie",
		"cannot-open": "Nie można otworzyć formularza", "no-rows": "Brak wierszy", "cell-yes": "tak", "cell-no": "nie", "actions": "Akcje", "of": "z",
		"prev-page": "Poprzednia strona", "next-page": "Następna strona",
		"add-row": "Dodaj", "edit-row": "Edytuj", "save-row": "Zatwierdź", "cancel-row": "Anuluj", "delete-row": "Usuń", "required-cell": "Wypełnij to pole", "required-check": "Zaznacz to pole", "required-item": "Wybierz co najmniej jedną pozycję",
		"min": "Co najmniej %s", "max": "Najwyżej %s", "min-date": "Nie wcześniej niż %s", "max-date": "Nie później niż %s", "too-long": "Najwięcej znaków: %d",
		"bad-email": "To nie jest adres e-mail", "bad-iban": "Nieprawidłowy numer rachunku. Zaczyna się od liter kraju, np. PL", "bad-nip": "Nieprawidłowy NIP",
		"bad-pesel": "Nieprawidłowy PESEL", "bad-phone": "To nie jest numer telefonu", "bad-postal-code-pl": "Wpisz kod pocztowy, np. 00-950", "bad-regon": "Nieprawidłowy REGON",
		"month-1": "styczeń", "month-2": "luty", "month-3": "marzec", "month-4": "kwiecień", "month-5": "maj", "month-6": "czerwiec", "month-7": "lipiec", "month-8": "sierpień", "month-9": "wrzesień", "month-10": "październik", "month-11": "listopad", "month-12": "grudzień",
		"weekday-1": "pon.", "weekday-2": "wt.", "weekday-3": "śr.", "weekday-4": "czw.", "weekday-5": "pt.", "weekday-6": "sob.", "weekday-7": "niedz.",
		"prev-month": "Poprzedni miesiąc", "next-month": "Następny miesiąc", "today": "Dziś",
		"lookup-none": "Nic nie znaleziono", "no-files": "Brak plików", "add-files": "Dodaj pliki",
		"check-all": "Zaznacz wszystkie wiersze", "check-row": "Zaznacz ten wiersz",
		"summary-sum": "Suma", "summary-count": "Liczba", "summary-min": "Min", "summary-max": "Maks", "summary-avg": "Średnia",
		"columns": "Kolumny", "search": "Szukaj", "available": "Dostępne", "chosen": "Wybrane", "choose-item": "Dodaj do wybranych", "drop-item": "Usuń z wybranych", "move-up": "Przesuń wyżej", "move-down": "Przesuń niżej", "pin": "Zapamiętuj widok", "defaults": "Ustawienia domyślne",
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

// cellCodec opisuje wartość kontrolki jako pole wiersza: typ pola oraz zamianę na tekst i z powrotem.
// Bez niego pole wiersza jest tekstem (albo prawdą/fałszem przy boolValue).
type cellCodec struct {
	typ    reflect.Type
	goName string // nazwa typu w szkielecie
	show   func(v reflect.Value, n *Node, loc locale) string
	read   func(raw string, n *Node) (reflect.Value, bool)
	bad    string // kod komunikatu dla tekstu, którego nie da się odczytać; pusty: zmiana jest pomijana
}

// initText i initBool ustawiają wartość początkową z pliku formularza.
func initText(b *binding, n *Node, s staticState) { *b.text, _ = s.textProp(n, "value") }
func initBool(b *binding, n *Node, s staticState) { *b.check = s.boolProp(n, "value", false) }
