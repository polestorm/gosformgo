# Plan

Kolejność i zakres: ADR 0001. Kolumnę „Stan” aktualizujemy po każdym kroku.

| Krok | Zakres | Stan |
|---|---|---|
| 0 | prototyp: parser, odbiorca HTML, zdarzenia przez serwer lokalny, tabela tymczasowa, panele | wykonany 2026-12-14 i 2026-12-15 |
| 1 | repozytorium w układzie rodziny, ADR-y, wymagania z testem pokrycia | wykonany 2026-12-15 |
| 2 | kontrolki w osobnych obszarach (pkt 19a) | wykonany 2026-12-15 |
| 2a | typy liczby i daty po stronie programu (ADR 0008) | wykonany 2026-12-15 |
| 3 | hasło, wybór pliku, dłuższy tekst (ADR 0009) | wykonany 2026-12-15 |
| 3a | przejścia między formularzami, okna modalne, postęp, motywy (ADR 0010) | wykonany 2026-12-15 |
| 3b | egzemplarze formularzy z identyfikatorem, właściciel, limity, `Ask`, „od nowa” (ADR 0011) | wykonany 2026-12-15; pinezka i ustawienia użytkownika razem z krokiem 4 |
| 4a | tabela przeglądowa: źródła, kolumny opt-in, wskazanie, akcje, strony, sortowanie (ADR 0012) | wykonany 2026-12-15 |
| 4b | filtr kolumn; magazyn ustawień (`App.Settings`), kolumny użytkownika, pinezka i ustawienia domyślne | wykonany 2026-12-15 |
| 4b+ | strona kontrolek (`sformdemo`, adres `/play/`): spis, edytor pliku, działający podgląd, motywy (ADR 0017) | wykonane 2026-12-15 |
| 4c | edycja w tabeli: `editable`, `insertable`, `deletable`, tryby `row` i `always`; koniec zapisu tymczasowego | wykonany 2026-12-15 |
| 4d | wiersz podsumowania (`summary`) i zaznaczanie wielu wierszy (`multiselect`); eksport CSV i lista wartości w filtrze odłożone za krok 5 | wykonany 2026-12-15 |
| 4e | karta niezgodności według QMS w `sformdemo`: jeden zapis, cztery etapy; braki formatu w `open-questions.md` | wykonana 2026-12-15 |
| 5 | próba na ksefbridge: ustawienia, certyfikat, lista faktur | zarzucona 2026-12-15, zastępuje ją krok 4e |
| 6 | odbiorca tekstowy ASCII/Unicode (ADR 0035): etap 1 rdzeń i podstawowe elementy; etapy 2–4: reszta elementów, `/play/` i `sform text`, kopiowanie do schowka | etapy 1–4 wykonane 2026-12-17 |
| przed v0.1.0 | menu okna `<menu>` ze skrótami (ADR 0037) | wykonane 2026-12-17; czeka próba skrótów Michała na `/play/keys` (Mac, Windows) |
| przed v0.1.0 | `sform schema`: XSD wyprowadzony z rejestru, z testem aktualności (ADR 0004 pkt 22) | — |
| przed v0.1.0 | pasek narzędzi `<toolbar>` (ADR 0038) | wykonane 2026-12-17 |
| przed v0.1.0 | podział okna `<split>` i pasek stanu `<status>` (ADR 0039) | wykonane 2026-12-17 |
| przed v0.1.0 | przeglądanie listy wyboru w oknie, `<lookup browse="dialog">` (ADR 0013 pkt 9) | wykonane 2026-12-18 |
| przed v0.1.0 | pytanie przed czynnością `confirm`, `confirmdelete` (ADR 0040) | wykonane 2026-12-18 |
| przed v0.1.0 | czynności standardowe `type` i metoda `Action` (ADR 0041, prośba SLOGIC) | wykonane 2026-12-18 |
| przed v0.1.0 | schemat XSD z rejestru `sform schema` i opis słownika ze zdarzeniami (ADR 0042) | wykonane 2026-12-18 |
| przed v0.1.0 | okno powodu `AskReason` (ADR 0022 pkt 6) | wykonane 2026-12-18; od 2026-12-23 `Window.Ask` z `Reason` (ADR 0040 pkt 24) |
| przed v0.1.0 | jedna reguła dla atrybutów: `var`, `Set`/`Get` (ADR 0043) | wykonane 2026-12-18 |
| przed v0.1.0 | `<grid>` zamiast `<table>`, `Grid[R]` zamiast `Table[R]` (ADR 0044, prośba SLOGIC) | wykonane 2026-12-19 |
| przed v0.1.0 | zdarzenia wspólne `onclick`, `onenter`, `onexit`, `onhover` i kontener w kontrakcie (ADR 0045, prośba Michała przez SLOGIC) | wykonane 2026-12-19 |
| przed v0.1.0 | układ `layout`/`fixed`/`captions`, `<group as>`, `caption` zamiast `label`, bez `panels`/`tabs`/`tab`/`fields` (ADR 0046) | wykonane 2026-12-20 |
| przed v0.1.0 | program bez struktury Go (ADR 0047): krok 1 — `Program`, `Listens`, `Handle`, `Window.Get`/`Set`, sprawdzenie przy starcie; kroki 2–4 — okna w dwóch krokach i wynik w typie, siatki, findery i klamry | kroki 1–4 wykonane 2026-12-20 |
| przed v0.1.0 | narzędzia pola `tools="copy clear"` na `<edit>` (ADR 0048); później te same narzędzia dla `number`, `date` i innych pól | wykonane 2026-12-20 (`<edit>`) |
| przed v0.1.0 | dane formularza `*.sdata.xml` (ADR 0061): krok 1 — czytanie, zapis, `Window.Data`/`LoadData`, `Preview.Data`, pliki danych galerii i karta „Dane” na `/play/`, schemat XSD 1.1 danych z formularza, `sform data`/`dataschema`/`check` z danymi; dalej `<data>` w pliku formularza | krok 1 wykonany 2026-12-22 |
| po v0.1.0 | wstępny sform ze struktury Go, jednorazowo, i funkcje kopiujące między modelem a formularzem (ADR 0003 pkt 11–12), jedno narzędzie | — |
| później | fuzzing i v0.1.0; po wydaniu kreator jako tryb projektowania w odbiorcy HTML, z zachowaniem komentarzy i formatowania pliku (ADR 0006 pkt 29); procedury w Pascalu przez gopasgo (ADR 0036; próba po rekordach gospodarza i `unit` w gopasgo) | — |

## Stan kryteriów MVP (ADR 0001)

| # | Stan na 2026-12-15 |
|---|---|
| K1 | spełnione w prototypie (`TestErrors`) |
| K2 | spełnione dla formularzy kontrahenta i faktury |
| K3 | spełnione; wiązanie przez refleksję przy starcie, nie przy kompilacji (ADR 0003 pkt 10, decyzja z 2026-12-17) |
| K4 | spełnione dla kontrolek i komórek tabeli tymczasowej |
| K5 | spełnione |
| K6 | w toku (2026-12-17): limity w parserze, fuzzery `FuzzForm` i `FuzzEvent`, testy losowych formularzy i zdarzeń; kampania 24 h rdzenia na `8ed7cb1` dla `FuzzForm` i `FuzzEvent` bez znalezisk (`docs/test-log.md`); brakuje `FuzzFormats` i kampanii na bieżącym kodzie |
| K7 | spełnione (`TestCoreNamesNoElement`); arkusz i skrypt mają fragmenty elementów |
| K8 | spełnione |
| K9 | spełnione (2026-12-16): karta przechodzi wszystkie etapy w `sformdemo`, z zatwierdzeniem powodem i hasłem (ADR 0022) |
| K10 | README w układzie rodziny (2026-12-17): słabsze strony, przykład programu sprawdzony uruchomieniem, Status z fuzzingiem, korpus testów, brak porównania z odesłaniem do metodologii; czeka na przegląd Michała |

## Układ kodu (od 2026-12-15)

Pakiet `sform`. Rdzeń nie wymienia żadnego elementu z nazwy; czyta rejestr.

- rdzeń: `element.go` (rejestr, opis elementu, atrybuty wspólne), `sform.go` (parser, kontrakt), `html.go`
  (odbiorca HTML: szkielet strony, etykieta, błąd, opakowanie kontrolki), `runtime.go` (wiązanie, zdarzenia,
  serwer lokalny), `skeleton.go`, `controls.go` (`Control`, `Panel`), `errors.go`, `assets/sform.css`, `assets/sform.js`;
- element w swoim pliku: `edit.go`, `number.go`, `date.go`, `check.go`, `choice.go`, `button.go`, `note.go`,
  kontenery `tabs.go`, `fields.go`, `group.go`, `panels.go`, `row.go`, `buttons.go`, oraz `grid.go`
  (tabela tymczasowa) i `file.go`; fragmenty arkusza i skryptu w `assets/` pod nazwą elementu.

Nowy element to nowy plik z `register(...)`; plików rdzenia i innych elementów się nie zmienia. Skrypt
elementu (`assets/grid.js`, `assets/file.js`) korzysta z `window.sform`, które wystawia rdzeń.

## Co zawiera prototyp

- `vocabulary.go`: słownik elementów i atrybutów w tabeli Go (zamiast XSD z pkt 22). Obejmuje `form`, `tabs`,
  `tab`, `fields`, `group`, `row`, `buttons`, `note`, `button`, `edit`, `number`, `date`, `check`, `choice`, `item`,
  `grid`, `column`. Akcje, menu, pasek narzędzi, pasek stanu i rozdzielacz są poza słownikiem, więc formularz
  9.3 jest nadal odrzucany; formularz faktury 9.2 przechodzi.
- `sform.go`: `Parse` zwraca drzewo i kontrakt (pola, procedury zdarzeń, wartości i źródła wymagane od programu);
  błędy mają stały kod i numer wiersza.
- `html.go`, `assets/sform.css`: renderer i jedyny arkusz. Bez wartości od programu daje podgląd (pkt 6).
- `cmd/sform`: `check`, `contract`, `render [-data wartości.json] [-o plik.html]`.
- `testdata/`: formularze 9.1 i 9.2, przykładowe wartości, wzorcowy HTML.

Zdarzenia przez serwer lokalny (dodane 2026-12-14):

- `controls.go`: typy strony programu (`Edit`, `Number`, `Date`, `Check`, `Choice`, `Button`, `Note`, `Panel`),
  każdy ze stanem `Visible`, `Enabled`, `ReadOnly`, `Error`. Kod pisze się jak w Delphi: `f.NIP.Value`,
  `f.Name.Error = "…"`, `f.Status.Visible = true`.
- `runtime.go`: `Bind(form, &struktura)` sprawdza przy starcie, czy struktura ma pole dla każdej nazwy i metodę
  dla każdej procedury, wartości w klamrach i źródła; wszystkie braki zgłasza naraz. `Handler()` serwuje stronę,
  arkusz, skrypt i punkt zdarzeń; odpowiada tylko na adres lokalny, a zdarzenie wymaga żetonu ze strony.
- Przebieg zdarzenia: strona przysyła bieżące wartości wszystkich kontrolek i numer stanu; program przyjmuje
  wartości (odrzuca zmianę kontrolki ukrytej, wyłączonej, tylko do odczytu i pozycję spoza listy), woła `onchange`
  dla każdej zmienionej kontrolki, potem `onclick`, i odsyła HTML tylko tych kontrolek, które się zmieniły, oraz
  zmiany widoczności kontenerów. Nieaktualny numer stanu i awaria procedury kończą się przysłaniem całego formularza.
- `assets/sform.js` (ok. 150 wierszy): zbiera wartości, wysyła zdarzenia po kolei, wstawia przysłany HTML i
  przywraca fokus. Niczego nie rysuje sam. Tryby `commit` i `typing`, Enter uruchamia przycisk domyślny, Esc
  przycisk anulowania, wskaźnik pracy po 0,25 s, blokowany tylko kliknięty przycisk (pkt 23, 24, 27).
- `skeleton.go`, `sform skeleton`: drukuje strukturę Go i puste metody z kontraktu formularza (zalążek pkt 10).
- `cmd/sformdemo`: formularze kontrahenta i faktury z procedurami w Go; `go run -C cmd/sformdemo .`, potem
  http://127.0.0.1:8765/. Sprawdzone w Chromie: przełączanie firma/osoba, porządkowanie i kontrola NIP,
  błąd przy polu, zapis Enterem; w fakturze wskazanie wiersza, przeliczanie wartości pozycji i podsumowania,
  dodawanie i usuwanie pozycji, błąd w komórce, pojawianie się kursu i panelu podzielonej płatności.

Czego prototyp nadal nie robi: wiązanie jest przez refleksję i sprawdzane przy starcie, a nie przy kompilacji
(pkt 10 zakłada generowany interfejs); maski `mask` nie są jeszcze obsługiwane (pozostałe sprawdzanie: ADR 0019); nie ma
akcji, menu, okien modalnych ani otwierania formularza z formularza; jeden program to jedno okno
i jeden stan (odświeżenie strony pokazuje ten sam stan).
