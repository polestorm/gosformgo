# 0007 GoGridGo a tabela sform

Status: **przyjęty** (stan faktyczny i propozycja) · 2026-12-14

Sprawdzone 2026-12-14 (`Projects/controls/gogridgo`, port PHP w `common/phpgrid7`). **Nie integruje się** z sform
i w prototypie nie jest używane. To inna kontrolka niż `<grid>`:

| | `<grid>` w sform | GoGridGo |
|---|---|---|
| Dane | wiersze w strukturze formularza | zapytanie SQL (`database/sql`); dane z Go przez tabelę tymczasową |
| Rola | edycja kilku, kilkudziesięciu pozycji | przeglądanie dużych zbiorów: filtry, sortowanie, stronicowanie, eksport |
| Komórki | kontrolki z wartością, błędem, zdarzeniem | tekst, formatowanie warunkowe, akcje wiersza |
| Odświeżanie | własny skrypt sform, stan w Go | HTMX i parametry adresu |
| Zależności | brak | excelize (eksport), własne CSS i JS, ikony Lucide |

Miejsce styku to lista tylko do odczytu, jak w przykładzie 9.3.

**[U] Bez drugiej kontrolki na wzór GoGridGo** (decyzja Michała z 2026-12-17; element nazywał się wtedy `<table>`, od 2026-12-19 `<grid>`, ADR 0044): przeglądanie robi `<grid>` w trybie przeglądowym (ADR 0012:
filtr, sortowanie, stronicowanie, podsumowanie, zaznaczanie, układ kolumn użytkownika), a GoGridGo zostaje osobnym
projektem do programów stron. Czego brakuje (eksport, bardzo duże zbiory), dorabiamy w `<grid>`, np. źródło
stronicowane po stronie programu, a nie przez osadzanie obcej kontrolki.
