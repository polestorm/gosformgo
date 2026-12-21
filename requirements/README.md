# Wymagania

Każde wymaganie ma identyfikator `PREFIKS-nnn`. Testy odwołują się do nich przez `REQ: PREFIKS-nnn`; test
`TestRequirementsCovered` (`internal/project`) sprawdza pokrycie w obie strony.

| Prefiks | Plik | Zakres | Status |
|---|---|---|---|
| `FMT` | `format.md` | plik sform: wczytanie, słownik, kontrakt, błędy | przyjęte |
| `HTML` | `html.md` | odbiorca HTML: wynik, podgląd, escapowanie | przyjęte |
| `RUN` | `runtime.md` | wiązanie z programem i zdarzenia przez serwer lokalny | przyjęte |
| `SAFE` | `safety.md` | zależności, dostęp do serwera, wrogie wejście | przyjęte poza SAFE-003 |
| `API` | `api.md` | repozytorium, układ kodu | przyjęte (API-001–004), reszta szkic |
| `CTL` | `controls.md` | kontrolki potrzebne do MVP i komponent tabeli | przyjęte CTL-001–015, reszta szkic |
| `APP` | `app.md` | program z wieloma formularzami, egzemplarze, właściciel | przyjęte |
| `TXT` | `text.md` | odbiorca tekstowy: ASCII i Unicode, układ w zadanej szerokości | przyjęte |
| `DATA` | `data.md` | dokument danych formularza `*.sdata.xml` (ADR 0061) | przyjęte |

## Szkic a wymaganie przyjęte

Plik ma wiersz `Status: szkic`, `Status: przyjęte` albo `Status: wycofane` (dokładnie te słowa, nic więcej
w wierszu); wiersz dotyczy tabel pod nim, do następnego takiego wiersza. `TestRequirementsCovered` wymaga testu
tylko dla wymagań przyjętych, ale odwołanie `REQ:` do nieistniejącego identyfikatora jest błędem zawsze.
Identyfikator raz przyjęty nie zmienia znaczenia; wymaganie wycofane przechodzi do tabeli `Status: wycofane`
z dopiskiem, co je zastąpiło.

Wymagania przyjęte 2026-12-15 opisują to, co prototyp robi i co sprawdzają jego testy. Krok planu zaczyna się
od przeglądu swoich szkiców.
