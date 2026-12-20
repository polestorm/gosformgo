# 0047 Program bez struktury Go: druga droga wiązania

Status: przyjęta [U] · 2026-12-20 (Michał zatwierdził szkic) · kroki 1 i 2 wdrożone 2026-12-20

## Kontekst

`Bind` wiąże formularz ze strukturą Go: pola struktury to kontrolki, metody to procedury, a zgodność sprawdza start
(K3). Głównym konsumentem sform będzie slogic (`goslogicgo`), a potem *pas; oba działają w Go, ale programu nie
kompilują: interpretują go w działającym procesie. Sesja SLOGIC (2026-12-20) wybrała ten wariant (B) z ADR 0002
slogic: limity kroków i pamięci liczone przez maszynę, jądro bez `os` i `net`, program uruchamiany z katalogu plików
bez kompilatora Go. Wygenerowany kod Go tego nie daje. Michał: „to rozstrzygnie SLOGIC i wtedy SFORM dostosujemy”.
Na tę drogę czekają: lista słuchanych zdarzeń (ADR 0045) i findery kolumn bez `source` (ADR 0013 pkt 10).

Odpowiedzi SLOGIC na 16 pytań SFORM są podstawą punktów niżej; [M] oznacza decyzję Michała.

## Decyzja (szkic)

1. **[U] Stan kontrolek trzyma sform** (Michał, 2026-12-20, za zdaniem SLOGIC i SFORM): wartości i właściwości kontrolek leżą w egzemplarzu
   okna, jak dziś pola struktury; program czyta i pisze je synchronicznie (`w.Get`, `w.Set`), także na innym oknie
   niż to, którego dotyczy bieżące zdarzenie. Zapis właściwości podlega `var` (ADR 0043). Program trzyma u siebie
   tylko to, czego kontrolka nie ma (kolumny rekordu bez pola, wartości z bazy, wiersze czekające na zapis).
2. **Jeden obiekt programu na aplikację** (`App`), interfejs w Go. Każde wywołanie dostaje egzemplarz okna (id i nazwa
   formularza). Wywołania jednego okna sform szereguje jak dziś; wywołanie w oknie A, które tworzy albo zmienia okno B,
   może wejść w program ponownie (create i show okna B) i nie może się zakleszczyć.
3. **Wartości w klamrach** program podaje na żądanie (`Value(okno, nazwa)`), bo pliki sform mogą je mieć; slogic ich
   nie używa, więc brak takiej wartości to błąd startu (pkt 16).
4. **Typy wartości**: tekst `string`, liczba całkowita `int64`, liczba dziesiętna `sform.Decimal` (nigdy przez
   `float64`; dostęp do współczynnika i skali albo tekstu kanonicznego), `bool`, data i data z godziną `time.Time`
   (data: dzień kalendarzowy, północ UTC; data z godziną: czas ścienny bez przeliczania stref; który z nich, mówi
   kontrakt), wartość pusta `nil`. Pozycje list: `[]sform.Item`.
5. **Jedno wejście zdarzeń**: `Handle(w, element, zdarzenie, args) error`. Argumenty nazwane: wiersz siatki to klucz
   i mapa kolumna→wartość; czynności standardowe (`type="save"` itd., ADR 0041) to zdarzenie `action` z nazwą
   czynności, w siatce z nazwą siatki i kluczem wiersza. Przypisanie z programu nie woła `change`, jak w Go.
6. **Dwa rodzaje błędu z `Handle`**: komunikat dla użytkownika (typ błędu rozpoznawany przez sform, w slogic
   instrukcja `fail "…"`), pokazany wprost, bez kodu; każdy inny błąd (baza, limit kroków) pokazany z kodem. Okno
   w obu przypadkach zostaje.
7. **Zapis**: przed czynnością `save` sform sprawdza pola (ADR 0019), potem woła `Handle(action save)`; zdarzenia
   „przed zapisem” i „po zapisie” robi slogic sam. `w.Validate()` daje to samo sprawdzenie pól dla zapisu wołanego
   z kodu.
8. **Okna w dwóch krokach**: `Create(formularz, argument)` wykonuje create synchronicznie i zwraca okno jeszcze
   niepokazane; program ustawia jego pola (`Set`, blok otwierającego w slogic); potem `Show()` albo `ShowModal()`,
   i dopiero wtedy przychodzi zdarzenie `show`. `ShowModal` blokuje wywołanie do zamknięcia okna i zwraca wynik (ten
   sam model co w Go). Kolejność slogic (ADR 0001 pkt 129): rekord albo `after new`, blok otwierającego, `on show`,
   okno na ekranie.
9. **[U] Wynik okna w jego typie** (Michał, 2026-12-20, wariant A): wartość dowolnego typu z pkt 4 albo pusta, bez zamiany na tekst; `result="…"` na przycisku
   daje tekst, zamknięcie krzyżykiem wartość pustą.
10. **Siatki ze źródłem programu**: `Rows(w, siatka, Query)` → wiersze (klucz i mapa kolumna→wartość) i liczba
    wszystkich; `Query` niesie sortowanie i filtry jako dane (kolumna, operator, wartość w typie kolumny), jak dziś
    `Grid.Source`. Program woła `Refresh(siatka)`, gdy jego wiersze się zmienią. Siatka bez źródła nie jest potrzebna.
11. **Edycja wierszy**: wstawienie, zmiana i usunięcie przychodzą jako zdarzenia z kluczem i mapą wartości; zapis do
    bazy robi program. Nowy wiersz program oddaje z wartościami domyślnymi i własnym kluczem tymczasowym. Po zmianie
    komórki program może zmienić inne komórki tego wiersza (`w.SetCell(siatka, klucz, kolumna, wartość)`). Błąd
    z `Handle` przy usunięciu zostawia wiersz.
12. **Findery**: `Find(w, klucz, tekst)` → zapisy z kolumnami z kontraktu; klucz to nazwa ze `source` albo
    `<siatka>.<pole>` (ADR 0013 pkt 10).
13. **Kontrakt dla programu**: pola w kolejności pliku z rodzajem, najbliższym nazwanym przodkiem (`Parent`), typem
    wartości, listą `var` i zdarzeniami elementu; dla siatki kolumny z typami i kolumny wyboru.
14. **Sprawdzenie przy starcie (K3)**: program podaje listę słuchanych par (element, zdarzenie), findery, źródła
    i wartości w klamrach; sform porównuje je z plikiem, a brak albo nadmiar to błąd startu, jak w `Bind`. Strona
    wysyła tylko słuchane zdarzenia (`data-sf-on`, ADR 0045).

## Szkic API (rozstrzygnięcie techniczne SFORM, nazwy do korekty przy wdrożeniu)

```go
// Program is a program without a Go struct for each form, such as an interpreter.
type Program interface {
	Listens(form string) []Listen // (element, event) pairs the program handles; checked at start
	Handle(w *Window, element, event string, args Args) error
	Value(w *Window, name string) (any, error)       // a name in braces
	Items(w *Window, source string) ([]Item, error)  // items of a choice
	Rows(w *Window, grid string, q Query) ([]Row, int, error)
	Find(w *Window, key, text string) ([]Row, error) // key: source or <grid>.<field>
}

type Row struct {
	Key    string         // opaque to sform: given by the program, returned unchanged
	Values map[string]any
}

// UserError is a message for the user, shown as it is, without a code.
type UserError struct{ Text string }
```

- `App.AddProgram(p Program, forms ...*Form)` rejestruje formularze z jednym programem (pkt 2).
- `Window` dostaje: `Get(element, attr) (any, error)`, `Set(element, attr, value) error`,
  `SetCell(grid, key, column, value) error`, `Refresh(grid)`, `Validate() bool`, `Create(form, arg) (*Window, error)`,
  `Show()`, `ShowAndWait() (any, error)`, `CloseWithValue(v any)`. `Get`, `Set`, `SetCell`, `Refresh` i `Create`
  zwracają błąd z kodem (nieznany element, właściwość spoza `var`, zły typ); `ShowAndWait` zwraca błąd, gdy okno
  zniknęło bez decyzji użytkownika (koniec programu, zerwana sesja), żeby program odróżnił to od krzyżyka.
- Uwagi SLOGIC (2026-12-20): klucz wiersza to tekst nieprzezroczysty dla sform (klucze złożone i tymczasowe składa
  program); argument `Create` sform oddaje w zdarzeniu `create` bez zaglądania; `Query` niesie sortowanie, filtry
  (kolumna, operator, wartość w typie kolumny) i stronę (od, ile) jako dane, nigdy tekst warunku.
- Wartość pola i kolumny wyboru to `Row` (klucz i kolumny z kontraktu), jak `Lookup.Row` w Go: sform rysuje
  wybrany zapis z tego, co trzyma, bez wołania programu. Program, który otwiera rekord z samym kluczem, ustawia `Row`
  sam (np. swoim finderem); osobnej metody `Lookup(klucz)` nie ma.
- Wdrożenie w krokach, każdy z testami i przykładem: (1) `Program`, stan okna, `Get`/`Set`, `Handle`, słuchane
  zdarzenia, sprawdzenie przy starcie; (2) okna w dwóch krokach i wynik w typie; (3) siatki: `Rows`, edycja wierszy,
  `SetCell`; (4) findery i wartości w klamrach.

## Wdrożenie

Krok 1 (2026-12-20, `sform/program.go`, wymaganie APP-011):

- `Program` ma na razie dwie metody, `Listens` i `Handle`. `Value`, `Items`, `Rows` i `Find` przyjdą w krokach 3 i 4
  jako osobne interfejsy, które program dokłada, gdy formularz ich potrzebuje; start sprawdza, czy je ma. Dzięki temu
  interfejs z kroku 1 się nie zmienia, a program bez siatek nie pisze pustych metod.
- Okno dostaje strukturę złożoną z kontraktu (jak podgląd, ADR 0017), a słuchane zdarzenie dostaje w kopii drzewa
  klasy procedurę o nazwie `~klucz~zdarzenie`; dalej działa ta sama droga co w Go. Nazwy nie trafiają na stronę.
- Czynności standardowe przychodzą zawsze jako `action` z nazwą w `args["action"]` i nazwą przycisku jako elementem;
  programu nie trzeba o nie pytać w `Listens`.
- Zdarzenie formularza (`create`, `show`) ma nazwę formularza jako element; `create` niesie `args["arg"]`.
- Element bez nazwy, któremu plik nadaje procedurę, jest błędem startu: program słucha po nazwach.
- Procedura z `events="by-name"`, której program nie słucha, nie jest błędem (jak w Go: kliknięcie nic nie woła).
- Błąd `Handle` w trakcie zdarzenia idzie drogą błędu procedury w Go (komunikat na stronie, okno zostaje);
  `UserError` pokazuje sam tekst. Błąd w `create` zatrzymuje otwarcie stroną „Nie można otworzyć formularza”.
- Krok 1 odrzuca przy starcie to, czego program bez struktury jeszcze nie poda: klamry, źródła list, siatki, wybór
  zapisu, drzewa i kalendarze.

Krok 2 (2026-12-20, wymaganie APP-012):

- `Window.Create(form, arg) (*Window, error)`, `Show() error`, `ShowAndWait() (any, error)`, `CloseWithValue(v any)`,
  `Validate() bool`. `Show` dostał błąd (okno nie z `Create`), żeby program nie zgadywał.
- Okno modalne oddaje wynik jednym kanałem dla Go i dla tej drogi (`closing`: wartość albo „zniknęło”). `ShowModal`
  w Go dalej daje tekst: wartość inna niż tekst daje `""`, tak jak dawniej porzucenie.
- Zniknięcie okna (wygaśnięcie, `CloseOwner`) daje w `ShowAndWait` błąd z nowym kodem `sform.window-gone`.
- `ShowAndWait` wolno wołać tylko w zdarzeniu okna, które wykonało `Create` (w Go: `ShowModal` z procedury).

## Do ustalenia

- Program w Go (`ShowModal`, `CloseWith`) zostaje przy wyniku tekstowym; typ dostaje tylko ta droga.
- Nazwy typów i metod Go (`Program`, `Window`, `Handle`…) po potwierdzeniu punktów.
- Czy `Bind` ma stać się szczególnym przypadkiem tej drogi (struktura jako jeden z programów), żeby była jedna
  implementacja; propozycja SFORM: tak, jeśli nie zmieni to zachowania `Bind`.
