# 0011 Egzemplarze formularzy: jeden program, wiele okien i wielu użytkowników

Status: **przyjęte; wykonane; punkty 15 i 16 według ADR 0012 pkt 18–20 (pinezka, ustawienia domyślne)** · 2026-12-15 (kierunek
i punkty 8–16 ustalone z Michałem; punkty 1–7 to szczegóły Claude'a zgodne z kierunkiem)

## Stan wykonania (2026-12-15)

Wykonane i pokryte testami (`requirements/app.md`): egzemplarze z identyfikatorem w adresie, formularze
jedno- i wieloegzemplarzowe, właściciel, wygasanie i limity, jeden aktywny widok, strony zastępcze, `Ask`,
„od nowa”. Odstępstwa i dopowiedzenia z wykonania, potwierdzone przez Michała 2026-12-15:

- **Rejestracja jest funkcją pakietu, nie metodą:** `sform.Register(app, form, func(c *sform.Create) (*InvoiceForm,
  error) {…})` i `sform.RegisterSingle`. Dzięki typowi z konstruktora niezgodność programu z formularzem
  wychodzi przy rejestracji (K3), a nie dopiero, gdy ktoś otworzy formularz.
- **`oncreate`:** nowy atrybut formularza, odpowiednik `OnCreate`. Wczytanie pliku nadaje kontrolkom wartości
  początkowe, więc to, co konstruktor wpisałby w pola kontrolek, zostałoby nadpisane. Konstruktor zapamiętuje
  argument i zależności, a procedura `oncreate` wypełnia formularz, raz, po wczytaniu.
- **Atrybut „od nowa” nazywa się `startover="true"`.**
- **Jednoegzemplarzowy też znika po `Close`** (następne otwarcie tworzy go od nowa); formularz dodany przez
  `Add` zachowuje stan.
- **Porzucone okno modalne**, które wygasło, oddaje pusty wynik, żeby czekająca procedura mogła się skończyć.
- **Ostrzeżenie przed wygaśnięciem** pojawia się 5 minut przed końcem (albo po 80% czasu, gdy jest krótszy).

Niewykonane: magazyn ustawień, podział stanu tabeli (pkt 15), pinezka i „ustawienia domyślne” (pkt 16):
czekają na komponent tabeli, bo dopiero on ma co zapamiętywać. Powiadomienia na żywo (pkt 13) czekają na kanał
od programu do strony. Ostrzeżenia przed wygaśnięciem nie sprawdzono w przeglądarce (wymaga czekania).

## Problem

W Delphi każdy użytkownik uruchamia własny proces: `Form1` z jego polami istnieje raz **na użytkownika**.
W programie sieciowym proces jest jeden, a użytkowników wielu. Dziś `App.Add(form, &InvoiceForm{})` dostaje
jedną gotową strukturę, więc:

- wszyscy widzą i zmieniają **te same pola**: Anna wpisuje NIP, Piotr odświeża stronę i widzi NIP Anny;
- jest jeden żeton i jeden licznik wersji strony na formularz, więc druga przeglądarka (albo druga karta)
  unieważnia stan pierwszej;
- zdarzenia jednego formularza idą po kolei pod jedną blokadą: długa procedura Anny (albo jej otwarte okno
  modalne) zatrzymuje Piotra;
- `Window.Open` zapisuje „kto otworzył” w formularzu, a nie u użytkownika.

Dla okna lokalnego (ksefbridge) to jest poprawne: jeden użytkownik, jeden stan, jak w Delphi. Dla QMS.Studio
nie.

## Kierunek (Michał, 2026-12-15): egzemplarz formularza z identyfikatorem

Jak w Delphi: klasa formularza (`TInvoiceForm`) to jedno, a egzemplarz (`Form: TForm`, wynik `Create`) drugie.
**Każde otwarcie formularza tworzy egzemplarz z własnym identyfikatorem i każdy kontakt strony z programem
niesie ten identyfikator.** Nie ma znaczenia, czy dwa egzemplarze otworzył jeden użytkownik (dwie faktury
w dwóch kartach), czy dwie osoby w pracy zespołowej: to po prostu dwa egzemplarze. Wcześniejsza propozycja
Claude'a („komplet formularzy na sesję”) jest przez to zastąpiona: sesja przestaje być pojemnikiem na stan.

## Propozycja szczegółów (Claude, do dyskusji)

1. **Program rejestruje klasę, czyli przepis:** `app.Register(form, func(c *sform.Create) any { return
   &InvoiceForm{db: db} })`. Egzemplarz ma własne pola, żeton, wersję strony, blokadę zdarzeń i postęp, więc
   egzemplarze nie widzą się i nie blokują nawzajem.
2. **Identyfikator jest w adresie:** `/InvoiceForm/7f3a…/`. Wejście pod `/InvoiceForm/` tworzy egzemplarz
   i przekierowuje pod jego adres. Identyfikator jest losowy, nie kolejny.
3. **Otwieranie z procedury jak w Delphi:** `w.Open("InvoiceForm", arg)` tworzy nowy egzemplarz (odpowiednik
   `TInvoiceForm.Create` + `Show`) i przekazuje mu argument (np. numer rekordu); `ShowModal` tak samo i czeka
   na wynik. „Kto mnie otworzył” wskazuje egzemplarz, nie nazwę formularza, więc `Close` wraca do właściwego.
4. **Koniec życia:** `Close` usuwa egzemplarz (jak `caFree`); egzemplarz bez zdarzeń przez podany czas jest
   usuwany sam; jest limit liczby egzemplarzy.
5. **Program lokalny się nie zmienia:** `app.Add(form, target)` zostaje jako „jeden egzemplarz tej klasy,
   utworzony od razu” (zmienna globalna `Form1` z Delphi).
6. **Do kogo należy egzemplarz, mówi program.** Sam identyfikator w adresie nie może być przepustką w programie
   dla wielu osób. Program podaje `app.Owner(r *http.Request) (key string, value any)` (logowanie należy do
   niego; w QMS `goauthgo`): egzemplarz pamięta klucz właściciela i odpowiada tylko jemu, a wartość (np.
   zalogowany użytkownik) dostaje przepis. W programie lokalnym właściciel jest jeden.
7. **Dane wspólne są sprawą programu** (baza, blokady rekordów).

## Ustalenia (Michał, 2026-12-15)

8. **[U] Rodzaj formularza wybiera program przy rejestracji** (to cecha klasy, nie wywołania):
   wieloegzemplarzowy (`app.Register`) albo jednoegzemplarzowy (`app.RegisterSingle`; nazwy do potwierdzenia
   przy pisaniu kodu). „Jeden” znaczy jeden na właściciela: wejście pod adres bez identyfikatora albo `Open`
   pokazuje istniejący egzemplarz i tworzy go tylko za pierwszym razem. `app.Add(form, obiekt)` to jeden
   egzemplarz na cały program (okno lokalne).
9. **[U] Ten sam adres w dwóch kartach to ten sam egzemplarz; aktywny jest jeden widok, ostatnio otwarty.**
   Adresu nie blokujemy (program nie wie wiarygodnie, czy karta żyje). Każde załadowanie strony dostaje numer
   widoku; poprzedni widok przy najbliższym kontakcie (a w tej samej przeglądarce od razu, kanałem między
   kartami) pokazuje „Formularz jest otwarty w innym oknie” z przyciskiem „Użyj tutaj”. Odświeżenie strony
   i ponowne otwarcie po przypadkowym zamknięciu po prostu działają. Gdy procedura egzemplarza czeka na okno
   modalne, każdy jego widok prowadzi do tego okna.
10. **[U] Restart programu: niezapisana praca ginie, i mówimy to wprost.** Strona, której egzemplarz przestał
    istnieć, dostaje komunikat i formularz otwarty od nowa, nigdy goły błąd ani po cichu pusty formularz.
    Stanu egzemplarzy sform nie zapisuje. Furtka na później, bez decyzji dziś: formularz może sam oddać
    i przyjąć szkic (para metod), a gdzie go trzymać, wskazuje program.

11. **[U] Adres usuniętego egzemplarza zależy od przyczyny.** Po `Close` prowadzi tam, dokąd prowadziło
    zamknięcie (do otwierającego albo do formularza głównego), bez komunikatu. Po wygaśnięciu albo restarcie
    strona pokazuje komunikat i przycisk powrotu do formularza głównego. Odtwarzanie formularza z argumentu
    w adresie zostaje na później.
12. **[U] Limity.** Egzemplarz bez zdarzeń wygasa po czasie ustawianym przez program (domyślnie 30 min); nie
    wygasa w trakcie procedury ani z otwartym oknem modalnym. Przed wygaśnięciem strona ostrzega i pozwala
    przedłużyć. Limit egzemplarzy na właściciela (domyślnie 50): po przekroczeniu `Open` zgłasza błąd
    z komunikatem, niczego nie usuwa po cichu. Limit na cały program ustawia program, bez wartości domyślnej.
    Limitu pamięci w bajtach nie ma (sform nie zmierzy struktury programu); przybliżeniem są liczba
    egzemplarzy i limit wgrywanego pliku.
13. **[U] Zmianę rekordu przez kogoś innego wykrywa program** (wersja rekordu w bazie), nie sform. Biblioteka
    daje gotowe okno pytania, odpowiednik `MessageDlg`: `w.Ask(tekst, odpowiedzi...)` zwraca wybraną
    odpowiedź; stoi na oknie modalnym z ADR 0010 i zastępuje własne formularze potwierdzeń. Powiadomienia na
    żywo („rekord 17 się zmienił”) później, razem z kanałem od programu do strony, który da też natychmiastowe
    odświeżanie drugiej karty.

14. **[U] Właściciela podaje program jedną funkcją** pytaną przy każdym żądaniu:
    `app.Owner = func(r *http.Request) (key string, value any, ok bool)`. Klucz rozróżnia właścicieli, wartość
    (np. zalogowany użytkownik) trafia do konstruktora formularza, `ok == false` odsyła pod adres logowania
    podany przez program. **Bez `Owner` właściciel jest jeden i sform przyjmuje tylko żądania lokalne**;
    wystawienie na sieć bez `Owner` kończy się odmową z komunikatem. Egzemplarze odpowiadają tylko swojemu
    kluczowi; `app.CloseOwner(key)` zamyka wszystkie egzemplarze właściciela (wylogowanie). Uprawnienia do
    formularza sprawdza konstruktor: zwraca błąd, a sform pokazuje go zamiast formularza. sform nie zna ról.
15. **[U] Stan tabeli dzieli się na dwa rodzaje.** Stan przeglądania (strona, wskazany wiersz, bieżący filtr
    i sortowanie) należy do egzemplarza. Układ (kolejność, szerokości i widoczność kolumn, domyślne
    sortowanie) to ustawienia użytkownika dla danej tabeli, wspólne dla jej egzemplarzy. Ustawienia trzyma
    magazyn podany przez program (odczyt i zapis po kluczu właściciel + formularz + tabela); bez magazynu układ
    żyje tylko w egzemplarzu. Zapisane filtry z nazwą to późniejszy etap komponentu tabeli.
16. **[U] Pinezka, ustawienia domyślne i „od nowa”** (pomysły Michała; wykonanie zaproponował Claude,
    potwierdzone 2026-12-15). Trzy przyciski w nagłówku formularza; rysuje je odbiorca, nie są kontrolkami w treści.
    - **Pinezka.** „Opt-in” dotyczy jej stanu, nie widoczności: pinezka jest widoczna na każdym formularzu,
      w którym użytkownik ma co ustawić (tabela, zakładki itp.), domyślnie **wyłączona**, i włącza ją
      użytkownik. Włączona znaczy: zamknięcie formularza zapamiętuje dla tego użytkownika także stan widoku,
      który zwykle ginie z egzemplarzem (filtry i sortowanie tabel, wybraną zakładkę), a następne otwarcie go
      przywraca. Sam stan pinezki też jest ustawieniem użytkownika. Formularz może z pinezki zrezygnować
      (opt-out atrybutem formularza). Formularz, w którym nie ma czego ustawiać, nie pokazuje ani pinezki, ani
      ustawień domyślnych; odbiorca wie to z rodzajów elementów, bez deklaracji.
    - **Ustawienia domyślne.** Zapomnij wszystko, co dla tego formularza i użytkownika jest zapamiętane,
      łącznie z układem kolumn z pkt 15. [P] Widoczne tylko wtedy, gdy cokolwiek jest zapamiętane.
    - **„Od nowa”.** Kasuje to, co użytkownik wpisał, i pokazuje formularz jak świeżo otwarty. [P] Wykonanie:
      sform nie czyści pól sam (nie wie, które wartości są początkowe), tylko tworzy egzemplarz ponownie tym
      samym konstruktorem i z tym samym argumentem, więc formularz rekordu wraca do stanu z bazy, a pusty do
      pustego. [U] Opt-in atrybutem formularza, bo to przycisk niszczący pracę; gdy cokolwiek zmieniono, pyta
      o potwierdzenie (`Ask`). Ustawień widoku nie rusza.
    - [U] Pinezka nie zapamiętuje wartości pól z danymi (to byłby szkic z pkt 10), tylko ustawienia widoku.
      Pinezka i ustawienia domyślne wymagają magazynu z pkt 15; bez niego się nie pokazują.

## Czego to nie zmienia

Formatu pliku, kontraktu, odbiorcy HTML ani kontrolek. Zmienia się tylko to, gdzie mieszka stan (`App`,
`Runtime`), dlatego warto to ustalić przed komponentem tabeli, który też będzie trzymał stan (strona, filtr,
sortowanie).
