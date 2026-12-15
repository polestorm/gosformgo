# 0011 Sesje: jeden program, wielu użytkowników

Status: **propozycja do dyskusji** · 2026-12-15 (Claude; Michał chce to omówić, nic nie jest ustalone ani
wykonane)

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

## Propozycja

1. **Sesja to odpowiednik uruchomionego programu Delphi.** Każda sesja ma własny komplet formularzy i własny
   stan; formularze jednej sesji widzą się nawzajem (`Open`, `ShowModal`), cudzych nie.
2. **Program rejestruje przepis, nie egzemplarz:**
   `app.Register(form, func(s *sform.Session) any { return &InvoiceForm{db: db, user: s.Value.(*User)} })`.
   Formularz sesji powstaje przy pierwszym otwarciu. `app.Add(form, target)` zostaje dla programu lokalnego
   (jedna sesja na proces), więc ksefbridge i demonstracja się nie zmieniają.
3. **Kto jest użytkownikiem, mówi program, nie sform.** Logowanie, hasła i role należą do programu (w QMS:
   `goauthgo`, `gopermgo`). Program podaje funkcję `app.SessionKey(r *http.Request) (key string, value any)`:
   klucz rozróżnia sesje, wartość (np. zalogowany użytkownik) trafia do przepisu. Bez klucza sform odsyła pod
   adres logowania podany przez program.
4. **Żeton, wersja strony, blokada zdarzeń, stan okien i postęp przechodzą do sesji.** Procedura jednego
   użytkownika nie zatrzymuje drugiego.
5. **Sesja ma czas życia:** bez zdarzeń przez podany czas (domyślnie np. 30 min) jest usuwana razem ze stanem;
   program może ją zamknąć sam (wylogowanie). Jest limit liczby sesji.
6. **Dane wspólne są sprawą programu.** sform pilnuje, by procedury jednej sesji szły po kolei; baza i inne
   zasoby dzielone między sesjami wymagają zwykłej ostrożności programu sieciowego.

## Pytania do rozmowy

- **Dwie karty przeglądarki tego samego użytkownika.** Jedna sesja (druga karta pokazuje ten sam formularz
  w tym samym stanie, jak drugie spojrzenie na to samo okno) czy osobne okna na kartę? Pierwsze jest prostsze
  i zgodne z dzisiejszym mechanizmem wersji; drugie przypomina dwa uruchomienia programu.
- **Kilka egzemplarzy tego samego formularza** (dwie faktury otwarte naraz): dziś formularz o danej nazwie
  jest w programie jeden, jak zmienna `Form1`. Rejestry QMS („otwórz rekord 17”) będą tego potrzebować:
  adres z identyfikatorem egzemplarza i `Window.OpenNew("InvoiceForm", arg)`?
- **Restart serwera**: stan sesji żyje w pamięci, więc ginie niezapisana praca. Wystarczy to powiedzieć
  wprost, czy stan ma dać się odtworzyć?
- **Dwie osoby edytujące ten sam rekord**: poza sform (blokady i wersje rekordu należą do programu), ale
  warto, by formularz umiał pokazać „rekord zmienił ktoś inny”.
- **Pamięć**: stan formularza z plikiem 32 MiB razy liczba sesji; limity na sesję?

## Czego to nie zmienia

Formatu pliku, kontraktu, odbiorcy HTML ani kontrolek. Zmienia się tylko to, gdzie mieszka stan (`App`,
`Runtime`), dlatego warto to ustalić przed komponentem tabeli, który też będzie trzymał stan (strona, filtr,
sortowanie).
